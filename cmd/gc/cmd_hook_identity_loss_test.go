package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestCmdHookRefusesLostSessionIdentity pins the loud refusal of a session
// shell whose identity was lost while its template and session context
// survived: GC_AGENT and GC_ALIAS both empty, GC_TEMPLATE/GC_SESSION_ID/
// GC_SESSION_NAME still set. That is the measured shape after an opencode
// server restart mid-session (bead gct-rgazp), and the old behavior silently
// substituted GC_TEMPLATE and ran the work query under an identity the shell
// never proved. bd reads an empty --assignee as no filter, so such a query can
// serve unassigned beads that belong to other seats.
func TestCmdHookRefusesLostSessionIdentity(t *testing.T) {
	clearGCEnv(t)
	disableManagedDoltRecoveryForTest(t)
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}

	cityDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(cityDir, ".gc"), 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(t.TempDir(), "work-query-ran")
	cityToml := `[workspace]
name = "test-city"

[[agent]]
name = "worker"
work_query = ` + strconv.Quote("touch "+sentinel+`; printf '[]'`) + `
` + builtinImportsTOML("core", "bd")
	writeBuiltinImportsLock(t, cityDir, "core", "bd")
	if err := os.WriteFile(filepath.Join(cityDir, "city.toml"), []byte(cityToml), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GC_CITY", cityDir)
	t.Setenv("GC_TEMPLATE", "worker")
	t.Setenv("GC_SESSION_ID", "sess-lost-identity")
	t.Setenv("GC_SESSION_NAME", "worker-1")
	t.Setenv("GC_AGENT", "")
	t.Setenv("GC_ALIAS", "")

	var stdout, stderr bytes.Buffer
	if code := cmdHookWithFormat(nil, false, "", &stdout, &stderr); code != 1 {
		t.Fatalf("cmdHookWithFormat() = %d, want 1 (refused under a lost identity); stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "session identity lost") {
		t.Fatalf("stderr = %q, want the session-identity-lost refusal", stderr.String())
	}
	if _, err := os.Stat(sentinel); !os.IsNotExist(err) {
		t.Fatalf("work query ran under a lost identity (sentinel err = %v)", err)
	}
}

// TestCmdHookKeepsTemplateContextWithRuntimeIdentity is the counterweight: a
// pool instance that keeps a runtime identity (GC_AGENT) still resolves its
// config through GC_TEMPLATE, so the refusal above cannot starve pool work.
func TestCmdHookKeepsTemplateContextWithRuntimeIdentity(t *testing.T) {
	clearGCEnv(t)
	disableManagedDoltRecoveryForTest(t)
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}

	cityDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(cityDir, ".gc"), 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(t.TempDir(), "work-query-ran")
	cityToml := `[workspace]
name = "test-city"

[[agent]]
name = "worker"
work_query = ` + strconv.Quote("touch "+sentinel+`; printf '[]'`) + `
` + builtinImportsTOML("core", "bd")
	writeBuiltinImportsLock(t, cityDir, "core", "bd")
	if err := os.WriteFile(filepath.Join(cityDir, "city.toml"), []byte(cityToml), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GC_CITY", cityDir)
	t.Setenv("GC_TEMPLATE", "worker")
	t.Setenv("GC_SESSION_ID", "sess-pool-identity")
	t.Setenv("GC_SESSION_NAME", "worker-1")
	t.Setenv("GC_AGENT", "worker-instance-abc")
	t.Setenv("GC_ALIAS", "")

	var stdout, stderr bytes.Buffer
	_ = cmdHookWithFormat(nil, false, "", &stdout, &stderr)
	if _, err := os.Stat(sentinel); err != nil {
		t.Fatalf("pool instance with a runtime identity did not run its work query: %v (stderr=%q)", err, stderr.String())
	}
}
