package scripts_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestMakefileTestEnvIgnoresUserGitConfiguration(t *testing.T) {
	repoRoot := repoRoot(t)
	makefile, err := os.ReadFile(filepath.Join(repoRoot, "Makefile"))
	if err != nil {
		t.Fatalf("read Makefile: %v", err)
	}

	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[commit]\n\tgpgsign = true\n"), 0o644); err != nil {
		t.Fatalf("write poisoned global git config: %v", err)
	}

	testMakefile := filepath.Join(t.TempDir(), "Makefile")
	content := string(makefile) + `
.PHONY: print-test-env-git
print-test-env-git:
	@$(TEST_ENV) sh -c 'printf "global=%s\nnosystem=%s\ngitdir=%s\ngpgsign=%s\n" "$$GIT_CONFIG_GLOBAL" "$$GIT_CONFIG_NOSYSTEM" "$${GIT_DIR-unset}" "$$(git config --global --get commit.gpgsign 2>/dev/null || printf unset)"'
`
	if err := os.WriteFile(testMakefile, []byte(content), 0o644); err != nil {
		t.Fatalf("write test Makefile: %v", err)
	}

	cmd := makeCommand("--no-print-directory", "-f", testMakefile, "print-test-env-git")
	cmd.Dir = repoRoot
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + home,
		"USER=" + os.Getenv("USER"),
		"SHELL=/bin/sh",
		"GIT_DIR=/poison/.git",
		// Makefile-internal `go env` probes must not download a toolchain
		// into the isolated HOME: the module cache's read-only files would
		// defeat t.TempDir cleanup.
		"GOTOOLCHAIN=local",
		"GOMODCACHE=" + filepath.Join(os.TempDir(), "gc-makefile-git-gomodcache"),
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make print-test-env-git failed: %v\n%s", err, out)
	}
	for _, want := range []string{
		"nosystem=1",
		"gitdir=unset",
		"gpgsign=unset",
	} {
		if !strings.Contains(string(out), want+"\n") {
			t.Errorf("TEST_ENV output missing %q:\n%s", want, out)
		}
	}

	// The global config is a real, writable, seeded file outside the user's
	// HOME — not the user's own config and not an unwritable sentinel (a
	// /dev/null sentinel breaks ensure_beads_role's global write path).
	var globalPath string
	for _, line := range strings.Split(string(out), "\n") {
		if v, ok := strings.CutPrefix(line, "global="); ok {
			globalPath = v
		}
	}
	if globalPath == "" {
		t.Fatalf("TEST_ENV output missing global= line:\n%s", out)
	}
	if strings.HasPrefix(globalPath, home+string(os.PathSeparator)) {
		t.Errorf("GIT_CONFIG_GLOBAL %q resolves under the poisoned HOME %q", globalPath, home)
	}
	info, err := os.Stat(globalPath)
	if err != nil {
		t.Fatalf("GIT_CONFIG_GLOBAL %q does not exist: %v", globalPath, err)
	}
	if info.Mode().Perm()&0o200 == 0 {
		t.Errorf("GIT_CONFIG_GLOBAL %q is not writable (mode %v)", globalPath, info.Mode())
	}
}

func TestShardTestEnvsIgnoreUserGitConfiguration(t *testing.T) {
	repoRoot := repoRoot(t)
	for _, path := range []string{
		"scripts/test-local-parallel",
		"scripts/test-go-test-shard",
		"scripts/test-integration-shard",
	} {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(repoRoot, path))
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			content := string(data)
			for _, pin := range []string{
				"GIT_CONFIG_NOSYSTEM=1",
				`GIT_CONFIG_GLOBAL="$gc_test_gitconfig"`,
				`gc_test_gitconfig="$("$repo_root/scripts/test-gitconfig-path")"`,
			} {
				if got := strings.Count(content, pin); got != 1 {
					t.Errorf("%s has %d occurrences of %q, want 1", path, got, pin)
				}
			}
			// ga-cesmzs: only test-local-parallel crosses a subprocess boundary
			// (the xargs fan-out worker), so only it must export the variable.
			if path == "scripts/test-local-parallel" {
				if got := strings.Count(content, "\nexport gc_test_gitconfig\n"); got != 1 {
					t.Errorf("%s must export gc_test_gitconfig for the xargs fan-out workers (found %d)", path, got)
				}
			}
		})
	}
}

// shellAssignment finds a SHELL assignment in an env -i allowlist. The leading
// guard keeps names such as GIT_SHELL from matching, and the value stops at
// whitespace or the line-continuation backslash.
var shellAssignment = regexp.MustCompile(`(?:^|[^A-Za-z0-9_])SHELL=([^\s\\]*)`)

// forwardedShell finds every spelling that copies the caller's SHELL into a
// nested environment: a make $$SHELL, a shell $SHELL, or ${SHELL:-...}. A make
// $(SHELL) is not one.
var forwardedShell = regexp.MustCompile(`\$\$?\{?SHELL\b`)

// TestRunnerTestEnvsPinPaneShell guards ga-yghhjf. A test that starts a tmux or
// herdr pane runs the environment's SHELL in it. Forward the invoking user's
// zsh into a fresh HOME and the pane opens zsh's new-user wizard, which
// swallows the text the test types. Every allowlist that builds a test
// environment therefore pins SHELL=/bin/sh once and never forwards the caller's
// value. The four are mirrored copies of one allowlist and change together
// (scripts/AGENTS.md).
func TestRunnerTestEnvsPinPaneShell(t *testing.T) {
	repoRoot := repoRoot(t)
	for _, path := range []string{
		"Makefile",
		"scripts/test-local-parallel",
		"scripts/test-go-test-shard",
		"scripts/test-integration-shard",
	} {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(repoRoot, path))
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			var pins []string
			for _, line := range strings.Split(string(data), "\n") {
				// A comment may explain the pin; only live text counts.
				if strings.HasPrefix(strings.TrimSpace(line), "#") {
					continue
				}
				if forwardedShell.MatchString(line) {
					t.Errorf("%s forwards the caller's SHELL: %s", path, strings.TrimSpace(line))
				}
				for _, m := range shellAssignment.FindAllStringSubmatch(line, -1) {
					pins = append(pins, m[1])
				}
			}
			if len(pins) != 1 || pins[0] != "/bin/sh" {
				t.Errorf("%s assigns SHELL %q, want exactly one assignment, to /bin/sh", path, pins)
			}
		})
	}
}

// TestSeededGitConfigDisablesBackgroundMaintenance pins the seeded global
// gitconfig's auto-maintenance switch. git 2.47 and later follow a fetch,
// commit or merge with `git maintenance run --auto --detach`: a background
// process that takes objects/maintenance.lock after the command exits, so a
// test's t.TempDir cleanup can race it ("unlinkat .../.git: directory not
// empty"). The seed reaches only the git processes that read the test env's
// GIT_CONFIG_GLOBAL. A script that replaces it, as the rbe-worker fetch.sh
// does, passes the switch on its own git calls
// (TestRBEWorkerFetchScriptInvariants). The seed is a literal heredoc, read
// here rather than run. Its name carries a version, because a host keeps an
// older seed (created once, never rewritten) until the name changes, so both
// of the script's path assignments, the temp dir's and the sandbox
// fallback's, must carry it.
func TestSeededGitConfigDisablesBackgroundMaintenance(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "scripts", "test-gitconfig-path"))
	if err != nil {
		t.Fatalf("read test-gitconfig-path: %v", err)
	}
	script := string(data)
	_, seed, ok := strings.Cut(script, "cat > \"$tmp\" <<'EOF'\n")
	if ok {
		seed, _, ok = strings.Cut(seed, "\nEOF\n")
	}
	if !ok {
		t.Fatal("test-gitconfig-path has no seed heredoc")
	}
	for _, want := range []string{"[maintenance]\n\tauto = false", "[gc]\n\tauto = 0"} {
		if !strings.Contains(seed, want) {
			t.Errorf("seeded gitconfig lacks %q:\n%s", want, seed)
		}
	}
	names := regexp.MustCompile(`(?m)^\s*path="\$temp_root/(gc-test-gitconfig-[^"]*)"$`).FindAllStringSubmatch(script, -1)
	if len(names) != 2 {
		t.Fatalf("test-gitconfig-path assigns the seed path %d times, want 2 (the temp dir and the sandbox fallback)", len(names))
	}
	for _, name := range names {
		if !strings.HasPrefix(name[1], "gc-test-gitconfig-v3-") {
			t.Errorf("test-gitconfig-path's seed name %s does not carry the version v2: a host with the older seed would keep it", name[1])
		}
	}
}

func TestHostPathPreservesComponentsAndMiseFailures(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	shells := []string{bash}
	if info, err := os.Stat("/bin/bash"); err == nil && !info.IsDir() && bash != "/bin/bash" {
		shells = append(shells, "/bin/bash")
	}
	script := filepath.Join(repoRoot(t), "scripts", "test-host-path")
	for _, shell := range shells {
		t.Run(shell, func(t *testing.T) {
			bin := t.TempDir()
			for _, tc := range []struct {
				name       string
				path       string
				mise       string
				want       string
				wantStderr string
				wantExit   int
			}{
				{name: "trailing", path: "/one:/two:", want: "/one:/two:\n"},
				{name: "empty components", path: ":/one::/two:", want: ":/one::/two:\n"},
				{name: "empty path", want: "\n"},
				{name: "spaces", path: "/one space:/two space:", want: "/one space:/two space:\n"},
				{
					name: "mise replaces only shims",
					path: bin + ":/fixture/mise/shims:/after:",
					mise: "printf '%s\\n' '/tools/go bin' /tools/node\n",
					want: bin + ":/tools/go bin:/tools/node:/after:\n",
				},
				{
					name:       "mise partial output fails",
					path:       bin + ":/fixture/mise/shims:/after:",
					mise:       "printf '%s\\n' /partial\nprintf '%s\\n' 'mise failed' >&2\nexit 47\n",
					wantStderr: "mise failed\n",
					wantExit:   47,
				},
				{
					name:       "mise empty output fails",
					path:       bin + ":/fixture/mise/shims:/after:",
					mise:       "exit 0\n",
					wantStderr: "test-host-path: mise bin-paths returned nothing\n",
					wantExit:   1,
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					writeExecutable(t, filepath.Join(bin, "mise"), "#!/bin/sh\n"+tc.mise)
					cmd := testCommand(shell, script)
					cmd.Env = []string{"PATH=" + tc.path}
					var stderr bytes.Buffer
					cmd.Stderr = &stderr
					out, err := cmd.Output()
					if tc.wantExit == 0 {
						if err != nil {
							t.Fatalf("helper: %v; stderr=%s", err, stderr.String())
						}
					} else {
						var exit *exec.ExitError
						if !errors.As(err, &exit) || exit.ExitCode() != tc.wantExit {
							t.Fatalf("helper error = %v, want exit %d; stderr=%s", err, tc.wantExit, stderr.String())
						}
					}
					if string(out) != tc.want || stderr.String() != tc.wantStderr {
						t.Fatalf("helper stdout=%q stderr=%q, want stdout=%q stderr=%q", out, stderr.String(), tc.want, tc.wantStderr)
					}
				})
			}
		})
	}
}

func TestMakefileTestEnvRejectsPartialHostPath(t *testing.T) {
	root := repoRoot(t)
	makefile, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	_, definition, ok := strings.Cut(string(makefile), "\nTEST_ENV = ")
	if !ok {
		t.Fatal("Makefile has no TEST_ENV definition")
	}
	definition, _, ok = strings.Cut(definition, "\n\n")
	if !ok {
		t.Fatal("Makefile TEST_ENV definition has no boundary")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"test-host-path", "test-gitconfig-path"} {
		data, err := os.ReadFile(filepath.Join(root, "scripts", name))
		if err != nil {
			t.Fatal(err)
		}
		writeExecutable(t, filepath.Join(dir, "scripts", name), string(data))
	}
	writeExecutable(t, filepath.Join(dir, "mise"), "#!/bin/sh\nprintf '%s\\n' /partial\nprintf '%s\\n' 'mise failed' >&2\nexit 47\n")
	writeTestFile(t, filepath.Join(dir, "Makefile"), "SHELL := /bin/sh\nTEST_ENV = "+definition+"\n.PHONY: probe\nprobe:\n\t@$(TEST_ENV) /bin/sh -c 'printf ran > child-ran'\n")
	cmd := makeCommand("--no-print-directory", "-f", filepath.Join(dir, "Makefile"), "probe")
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + dir + ":/fixture/mise/shims:" + os.Getenv("PATH"), "HOME=" + dir, "TMPDIR=" + dir}
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "mise failed\n") {
		t.Fatalf("make error=%v output=%s, want failed mise status and stderr", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "child-ran")); !os.IsNotExist(err) {
		t.Fatalf("TEST_ENV ran its child after an invalid PATH: %v; output=%s", err, out)
	}
}
