//go:build darwin

package main

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gastownhall/gascity/internal/processgroup"
)

// lsofLockHoldersRunner runs lsof and keeps stderr, where lsof reports the
// processes it could not inspect. Tests substitute it.
var lsofLockHoldersRunner = func(args ...string) (stdout, stderr []byte, err error) {
	return lsofOutputWithStderr(args...)
}

// managedDoltLsofLockHolders lists every process with lockPath open. The
// listing is complete only for processes lsof can inspect (those running as
// gc's uid, or every process when gc runs as root). -w would hide the warning
// that one could not be inspected, so lsof runs without it and any stderr
// output makes the listing indeterminate: a sole open target is the sole
// possible holder only on a complete listing, and an flock holder must retain
// an open descriptor. Any lsof failure remains indeterminate and fails closed.
var managedDoltLsofLockHolders = func(lockPath string) ([]byte, error) {
	out, warnings, err := lsofLockHoldersRunner("-F0p", lockPath)
	if err != nil {
		return nil, err
	}
	if msg := strings.TrimSpace(string(warnings)); msg != "" {
		return nil, fmt.Errorf("lsof could not inspect every process (listing may be incomplete): %s", msg)
	}
	return out, nil
}

// managedDoltLockHolderPIDs resolves flock ownership on Darwin through lsof.
// Darwin has no /proc/locks, but lsof can enumerate every PID with the lock
// file open. The generic gate has already proved the file is flock-held; it
// permits SIGKILL only when this listing contains the target alone.
func managedDoltLockHolderPIDs(lockPath, _ string) ([]int, error) {
	out, err := managedDoltLsofLockHolders(lockPath)
	if err != nil {
		return nil, fmt.Errorf("inspect lock file %s with lsof: %w", lockPath, err)
	}
	pids, err := parseManagedDoltLsofHolderPIDs(out)
	if err != nil {
		return nil, fmt.Errorf("parse lsof holders for %s: %w", lockPath, err)
	}
	return pids, nil
}

func parseManagedDoltLsofHolderPIDs(out []byte) ([]int, error) {
	seen := make(map[int]struct{})
	for _, raw := range strings.Split(string(out), "\x00") {
		field := strings.Trim(raw, "\r\n")
		if !strings.HasPrefix(field, "p") {
			continue
		}
		pid, err := strconv.Atoi(strings.TrimPrefix(field, "p"))
		if err != nil || pid <= 0 {
			return nil, fmt.Errorf("invalid pid field %q", field)
		}
		seen[pid] = struct{}{}
	}
	pids := make([]int, 0, len(seen))
	for pid := range seen {
		pids = append(pids, pid)
	}
	sort.Ints(pids)
	return pids, nil
}

// lsofOutputWithStderr runs lsof under the shared timeout and returns stdout
// and stderr separately, so the caller can refuse an incomplete listing.
func lsofOutputWithStderr(args ...string) (stdout, stderr []byte, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), lsofCommandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "lsof", args...)
	cmd.WaitDelay = 100 * time.Millisecond
	processgroup.StartCommandInNewGroup(cmd)
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return processgroup.KillCommandGroup(cmd, 0, processgroup.Options{})
	}
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	runErr := cmd.Run()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return out.Bytes(), errOut.Bytes(), fmt.Errorf("lsof: %w", ctxErr)
	}
	return out.Bytes(), errOut.Bytes(), runErr
}
