//go:build integration

package tmux

import (
	"bytes"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProvider_BlockedSocket(t *testing.T) {
	t.Setenv("TMUX_TMPDIR", t.TempDir())
	cfg := DefaultConfig()
	cfg.SocketName = "blocked"
	path := namedSocketPath(cfg.SocketName)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Net: "unix", Name: path})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := listener.Close(); err != nil {
			t.Error(err)
		}
	})
	provider := NewProviderWithConfig(cfg)
	var logs bytes.Buffer
	restore := captureLog(&logs)
	defer restore()
	if provider.IsRunning("unknown") {
		t.Fatal("unresponsive socket reported a running session")
	}
	if !strings.Contains(logs.String(), "refresh failed") {
		t.Fatalf("unresponsive socket did not report its observation failure: %s", logs.String())
	}
	if err := listener.SetDeadline(time.Now().Add(fetchTimeout)); err != nil {
		t.Fatal(err)
	}
	conn, err := listener.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := conn.SetReadDeadline(time.Now().Add(fetchTimeout)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, conn); err != nil {
		t.Fatalf("canceled tmux client kept its socket connection open: %v", err)
	}
}
