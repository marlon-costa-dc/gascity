//go:build unix

package dolt_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// publish_allowed is the one gate both publishers call before a push.
func TestPublishAllowed(t *testing.T) {
	library := filepath.Join(repoRoot(t), "assets/scripts/runtime.sh")
	deny, err := exec.LookPath("false")
	if err != nil {
		t.Fatalf("look up false: %v", err)
	}
	// The guard records what it reads, proving the URL arrives on stdin.
	seen := filepath.Join(t.TempDir(), "seen")
	allow := filepath.Join(t.TempDir(), "allow")
	if err := os.WriteFile(allow, []byte("#!/bin/sh\ncat > '"+seen+"'\n"), 0o755); err != nil {
		t.Fatalf("write guard: %v", err)
	}
	for _, tc := range []struct {
		name, guard, url string
		want             bool
	}{
		{"local without a guard", "", "file:///data/backup", true},
		{"network without a guard", "", "https://example.invalid/db", false},
		{"network refused by the guard", deny, "https://example.invalid/db", false},
		{"network allowed by the guard", allow, "git+ssh://example.invalid/db", true},
		{"unknown destination", allow, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// runtime.sh resolves its paths from the city before defining anything.
			cmd := exec.Command("sh", "-c", `. "$1" && publish_allowed "$2"`, "sh", library, tc.url)
			cmd.Env = append(filteredEnv("GC_DOLT_PUBLISH_GUARD", "GC_CITY_PATH", "GC_PACK_DIR"),
				"GC_CITY_PATH="+t.TempDir(),
				"GC_PACK_DIR="+repoRoot(t),
				"GC_DOLT_PORT=1",
				"GC_DOLT_PUBLISH_GUARD="+tc.guard,
			)
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.want {
				t.Fatalf("publish_allowed(%q) allowed=%v, want %v:\n%s", tc.url, err == nil, tc.want, out)
			}
		})
	}
	got, err := os.ReadFile(seen)
	if err != nil || string(got) != "git+ssh://example.invalid/db\n" {
		t.Fatalf("guard stdin = %q, err %v", got, err)
	}
}
