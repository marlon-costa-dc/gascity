//go:build integration && unix

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMailKeyedRetryOnBdKeepsBodiesBdMayTrim proves against the real bd store
// that a keyed retry still answers with the first message when the body, and so
// the title derived from its first line, ends in white space.
func TestMailKeyedRetryOnBdKeepsBodiesBdMayTrim(t *testing.T) {
	env := newIsolatedCommandEnv(t, true)
	name := uniqueCityName()
	cityDir := filepath.Join(t.TempDir(), name)
	configPath := filepath.Join(t.TempDir(), name+".toml")
	cityToml := "[workspace]\nname = " + quote(name) +
		"\n\n[session]\nprovider = \"subprocess\"\n" +
		"\n[[agent]]\nname = \"mayor\"\nstart_command = \"sleep 300\"\n" +
		"\n[[named_session]]\ntemplate = \"mayor\"\n"
	if err := os.WriteFile(configPath, []byte(cityToml), 0o644); err != nil {
		t.Fatalf("writing config: %v", err)
	}
	registerIntegrationDoltSQLServerCleanup(t, cityDir)
	out, err := retryOnDoltDirtyTableMigrationRace(func() (string, error) {
		return runGCDoltWithEnv(env, "", "init", "--skip-provider-readiness", "--file", configPath, cityDir)
	})
	if err != nil {
		t.Fatalf("gc init failed: %v\noutput: %s", err, out)
	}
	t.Cleanup(func() {
		runGCDoltWithEnv(env, "", "stop", cityDir)                //nolint:errcheck
		runGCDoltWithEnv(env, "", "supervisor", "stop", "--wait") //nolint:errcheck
		cleanupTestCityDir(cityDir)
	})

	for key, body := range map[string]string{
		"space":   "first line ends in a space \nsecond line",
		"return":  "first line ends in a return\r\nsecond line",
		"newline": "body ends in a newline\n",
		"leading": "  body starts with spaces",
	} {
		send := []string{"mail", "send", "mayor", body, "--request-key", key}
		if out, err := runGCDoltWithEnv(env, cityDir, send...); err != nil || !strings.Contains(out, "Sent message") {
			t.Errorf("%s: first send: %v\noutput: %s", key, err, out)
			continue
		}
		if out, err := runGCDoltWithEnv(env, cityDir, send...); err != nil || !strings.Contains(out, "Suppressed duplicate") {
			t.Errorf("%s: retry: %v\noutput: %s", key, err, out)
		}
	}
}

// TestMailKeyedSendSurvivesSupervisorRestart proves that mail between
// persistent addresses with no session outlives a supervisor restart, and that
// a retry with the same request key still answers with the first message. The
// sender stands for a session Gas City did not start: it declares its address
// in GC_ALIAS.
func TestMailKeyedSendSurvivesSupervisorRestart(t *testing.T) {
	env := newIsolatedCommandEnv(t, false)
	name := uniqueCityName()
	cityDir := filepath.Join(t.TempDir(), name)
	configPath := filepath.Join(t.TempDir(), name+".toml")
	cityToml := "[workspace]\nname = " + quote(name) +
		"\n\n[beads]\nprovider = \"file\"\n\n[session]\nprovider = \"subprocess\"\n" +
		"\n[[agent]]\nname = \"mayor\"\nstart_command = \"sleep 300\"\n" +
		"\n[[agent]]\nname = \"desk\"\nstart_command = \"sleep 300\"\n" +
		"\n[[named_session]]\ntemplate = \"mayor\"\n" +
		"\n[[named_session]]\ntemplate = \"desk\"\n"
	if err := os.WriteFile(configPath, []byte(cityToml), 0o644); err != nil {
		t.Fatalf("writing config: %v", err)
	}
	out, err := runGCWithEnv(env, "", "init", "--skip-provider-readiness", "--file", configPath, cityDir)
	if err != nil {
		t.Fatalf("gc init failed: %v\noutput: %s", err, out)
	}
	t.Cleanup(func() {
		runGCWithEnv(env, "", "stop", cityDir)                //nolint:errcheck
		runGCWithEnv(env, "", "supervisor", "stop", "--wait") //nolint:errcheck
		cleanupTestCityDir(cityDir)
	})

	gcAs := func(alias string, args ...string) string {
		t.Helper()
		out, err := runGCWithEnv(replaceEnv(env, "GC_ALIAS", alias), cityDir, args...)
		if err != nil {
			t.Fatalf("gc %s as %s: %v\noutput: %s", strings.Join(args, " "), alias, err, out)
		}
		return out
	}
	send := []string{"mail", "send", "mayor", "review is ready", "--request-key", "req-1"}

	first := gcAs("desk", send...)
	if !strings.Contains(first, "Sent message") {
		t.Fatalf("first send: %s", first)
	}
	id := strings.Fields(first)[2]
	before := gcAs("", "supervisor", "status")

	restartIsolatedSupervisor(t, env)

	if after := gcAs("", "supervisor", "status"); after == before {
		t.Fatalf("supervisor did not restart: %s", after)
	}
	if retry := gcAs("desk", send...); !strings.Contains(retry, "Suppressed duplicate of "+id) {
		t.Fatalf("retry after restart did not answer with %s: %s", id, retry)
	}
	// One row for the one message: its ID appears once.
	if inbox := gcAs("mayor", "mail", "inbox"); strings.Count(inbox, id) != 1 || strings.Count(inbox, " desk ") != 1 {
		t.Fatalf("mayor inbox: %s", inbox)
	}
	if sessions := gcAs("", "session", "list"); strings.Contains(sessions, "mayor") || strings.Contains(sessions, "desk") {
		t.Fatalf("delivery created a session: %s", sessions)
	}
}
