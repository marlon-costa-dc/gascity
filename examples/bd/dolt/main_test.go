package dolt_test

import (
	"os"
	"os/exec"
	"testing"
)

func TestMain(m *testing.M) {
	// Prevent dolt's event-flush goroutine from blocking subprocess exit
	// for up to 10 minutes. filteredEnv() passes through env vars not in
	// its blocklist, so this propagates to all subprocess dolt invocations.
	if err := os.Setenv("DOLT_DISABLE_EVENT_FLUSH", "true"); err != nil {
		panic(err)
	}
	// Pushes to network remotes are refused without a publish guard; the push
	// tests use stubbed remotes and allow them all. The guard tests unset it.
	allow, err := exec.LookPath("true")
	if err != nil {
		panic(err)
	}
	if err := os.Setenv("GC_DOLT_PUBLISH_GUARD", allow); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// TestDoltEventFlushDisabledInTestProcess pins the TestMain contract:
// DOLT_DISABLE_EVENT_FLUSH must be true in the test process so dolt
// subprocesses do not block on event-flush goroutine exit.
func TestDoltEventFlushDisabledInTestProcess(t *testing.T) {
	if os.Getenv("DOLT_DISABLE_EVENT_FLUSH") != "true" {
		t.Fatal("DOLT_DISABLE_EVENT_FLUSH not set to true by TestMain — dolt subprocesses will hang for up to 10 min on event flush")
	}
}
