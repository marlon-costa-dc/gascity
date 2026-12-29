// Gas City hooks for OpenCode.
// Installed by gc into {workDir}/.opencode/plugins/gascity.js

import { execFile } from "node:child_process";
import fs from "node:fs/promises";
import path from "node:path";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);
const GC_OPENCODE_HOOK_VERSION = 8;
const GC_BIN = process.env.GC_BIN || "gc";
const PATH_PREFIX =
  `/opt/homebrew/bin:/usr/local/bin:${process.env.HOME}/go/bin:${process.env.HOME}/.local/bin:`;
const RECENT_USER_MESSAGES = 64;

async function runCommand(directory, args, warnOnFailure, extraEnv = {}) {
  try {
    const pending = execFileAsync(GC_BIN, args, {
      cwd: directory,
      encoding: "utf-8",
      timeout: 30000,
      env: {
        ...process.env,
        ...extraEnv,
        PATH: PATH_PREFIX + (process.env.PATH || ""),
      },
    });
    pending.child.stdin?.end();
    const { stdout, stderr } = await pending;
    logRunStderr(stderr);
    return stdout.trim();
  } catch (err) {
    if (warnOnFailure) {
      logRunFailure(args, directory, err);
    }
    return "";
  }
}

async function run(directory, ...args) {
  return runCommand(directory, args, false);
}

async function runWithWarning(directory, ...args) {
  return runCommand(directory, args, true);
}

function logRunFailure(args, directory, err) {
  try {
    const detail =
      (err && (err.code || err.signal || err.message)) || "unknown error";
    console.warn(
      "gascity opencode plugin:",
      `${GC_BIN} ${args.join(" ")}`,
      "cwd",
      directory,
      "failed:",
      detail,
    );
  } catch {
    return;
  }
}

function logRunStderr(stderr) {
  try {
    const detail = String(stderr || "").trim();
    if (detail) {
      console.warn("gascity opencode plugin:", detail);
    }
  } catch {
    return;
  }
}

function unwrapData(result) {
  if (result && typeof result === "object" && "data" in result) {
    return result.data;
  }
  return result;
}

function safeSessionID(sessionID) {
  return String(sessionID || "").replace(/[^A-Za-z0-9_.-]/g, "_");
}

function sessionIDFromEvent(event) {
  return (
    event?.data?.sessionID ||
    event?.data?.info?.sessionID ||
    event?.properties?.sessionID ||
    event?.properties?.info?.sessionID ||
    event?.properties?.message?.info?.sessionID ||
    ""
  );
}

function providerSessionEnv(sessionID) {
  sessionID = String(sessionID || "");
  const env = { GC_PROVIDER_SESSION_ID_REQUIRED: "opencode" };
  if (!sessionID) {
    return env;
  }
  env.GC_PROVIDER_SESSION_ID = sessionID;
  return env;
}

async function mirrorTranscript(directory, client, sessionID) {
  const exportDir = process.env.GC_OPENCODE_TRANSCRIPT_DIR || "";
  const safeID = safeSessionID(sessionID);
  if (!exportDir || !safeID || !client?.session?.get) {
    return;
  }

  try {
    const getMessages =
      typeof client.session.context === "function"
        ? () => client.session.context({ sessionID })
        : () => client.session.messages({ path: { id: sessionID } });
    const [infoResult, messagesResult] = await Promise.all([
      client.session.get(
        typeof client.session.context === "function"
          ? { sessionID }
          : { path: { id: sessionID } },
      ),
      getMessages(),
    ]);
    const info = unwrapData(infoResult) || {};
    const messages = unwrapData(messagesResult) || [];
    if (!info.directory) {
      info.directory = directory;
    }
    await fs.mkdir(exportDir, { recursive: true });
    const dst = path.join(exportDir, `${safeID}.json`);
    const tmp = `${dst}.tmp`;
    await fs.writeFile(tmp, JSON.stringify({ info, messages }, null, 2));
    await fs.rename(tmp, dst);
  } catch {
    return;
  }
}

export default {
  id: "gascity",
  async setup(ctx) {
    const directory = ctx?.location?.directory || process.cwd();
    const client = ctx;
    let cachedPrime = null;

  const turns = new Map();
  const childSessions = new Set();

  async function readPrime(force = false, extraEnv = {}) {
    if (force || cachedPrime === null) {
      cachedPrime = await runCommand(directory, ["prime", "--hook"], false, extraEnv);
    }
    return cachedPrime;
  }

  function prependText(existing, prefix) {
    return existing ? prefix + "\n\n" + existing : prefix;
  }

  async function readVolatile() {
    const nudges = await run(directory, "nudge", "drain", "--inject");
    const mail = await run(directory, "mail", "check", "--inject");
    return [nudges, mail].filter(Boolean).join("\n\n");
  }

  function turnState(sessionID) {
    sessionID = String(sessionID || "");
    if (!sessionID) {
      return null;
    }
    let state = turns.get(sessionID);
    if (!state) {
      state = {
        currentTurnID: "",
        drainedTurnID: null,
        volatile: Promise.resolve(""),
        userMessageIDs: new Set(),
      };
      turns.set(sessionID, state);
    }
    return state;
  }

  function openTurn(sessionID, messageID) {
    const state = turnState(sessionID);
    if (!state || !messageID) {
      return;
    }
    messageID = String(messageID);
    if (state.userMessageIDs.has(messageID)) {
      return;
    }
    state.userMessageIDs.add(messageID);
    if (state.userMessageIDs.size > RECENT_USER_MESSAGES) {
      state.userMessageIDs.delete(state.userMessageIDs.values().next().value);
    }
    state.currentTurnID = messageID;
  }

  async function readTurnVolatile(sessionID) {
    const state = turnState(sessionID);
    if (!state || !state.currentTurnID) {
      return readVolatile();
    }
    if (state.drainedTurnID !== state.currentTurnID) {
      state.drainedTurnID = state.currentTurnID;
      state.volatile = readVolatile();
    }
    return state.volatile;
  }

  async function isChildSession(sessionID, event) {
    if (!sessionID) {
      return false;
    }
    if (childSessions.has(sessionID)) {
      return true;
    }
    let info = event?.data?.info || event?.data || event?.properties?.info;
    if (!info && client?.session?.get) {
      try {
        info = unwrapData(
          await client.session.get(
            typeof client.session.context === "function"
              ? { sessionID }
              : { path: { id: sessionID } },
          ),
        );
      } catch {
        info = null;
      }
    }
    if (info?.parentID) {
      childSessions.add(sessionID);
      return true;
    }
    return false;
  }

  function prependStableSystem(system, prime) {
    if (!prime) {
      return;
    }
    const first = system[0];
    if (typeof first === "string") {
      system[0] = prependText(first, prime);
    } else if (first && typeof first === "object" && typeof first.text === "string") {
      system[0] = { ...first, text: prependText(first.text, prime) };
    } else {
      system.unshift({ type: "text", text: prime });
    }
  }

  function appendVolatileSystem(system, volatile) {
    if (volatile) {
      system.push({ type: "text", text: volatile });
    }
  }

    await ctx.session.hook("context", async (input) => {
      const prime = await readPrime();
      const volatile = await readTurnVolatile(input?.sessionID);
      prependStableSystem(input.system, prime);
      appendVolatileSystem(input.system, volatile);
    });

    await ctx.session.hook("compaction", async (input) => {
      const handoff = await runWithWarning(directory, "handoff", "--auto", "context cycle");
      if (!handoff) {
        return;
      }
      appendVolatileSystem(input.system, handoff);
    });

    const controller = new AbortController();
    void (async () => {
      for await (const event of ctx.event.subscribe({
        signal: controller.signal,
        types: ["session.created", "session.compaction.ended", "session.idle"],
      })) {
        try {
          const sessionID = sessionIDFromEvent(event);
          if (event.type === "session.created") {
            const location = event?.data?.location?.directory;
            if (location && location !== directory) {
              continue;
            }
            if (!(await isChildSession(sessionID, event))) {
              await readPrime(true, providerSessionEnv(sessionID));
            }
            await mirrorTranscript(directory, client, sessionID);
          } else if (event.type === "session.compaction.ended") {
            if (!(await isChildSession(sessionID, event))) {
              await readPrime(true, providerSessionEnv(sessionID));
            }
            await mirrorTranscript(directory, client, sessionID);
          } else if (event.type === "session.idle") {
            await mirrorTranscript(directory, client, sessionID);
          }
        } catch (error) {
          console.error("gascity opencode plugin event:", error);
        }
      }
    })().catch((error) => {
      if (!controller.signal.aborted) {
        console.error("gascity opencode plugin event stream:", error);
      }
    });
    return () => controller.abort();
  },
};
