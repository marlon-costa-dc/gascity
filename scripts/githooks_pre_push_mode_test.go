package scripts_test

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPrePushSuiteModeMatrix(t *testing.T) {
	for _, tc := range []struct {
		name, mode, announce    string
		noBazel, noGo, stalePin bool
		infoExit                string
		wantCode                int
		wantBazel, wantMake     string
		wantText                []string
	}{
		{name: "auto without executor uses cache", wantBazel: prePushBazelCacheArgs},
		{name: "remote executor uses rbe", announce: announceHome, wantBazel: prePushBazelRBEArgs},
		{
			name: "stale remote pin falls back to cache", announce: announceHome, stalePin: true, wantBazel: prePushBazelCacheArgs,
			wantText: []string{"not executing remotely", "Rebase onto main"},
		},
		{name: "no bazel uses Go", noBazel: true, wantMake: prePushMakeArgs, wantText: []string{"bazel is not installed"}},
		{name: "missing pinned Go uses Go", noGo: true, wantMake: prePushMakeArgs, wantText: []string{"no go on .bazelrc's pinned test PATH"}},
		{name: "unreadable executor options stay fatal", infoExit: "2", wantCode: 2, wantText: []string{"could not read"}},
		{name: "forced cache", mode: "cache", wantBazel: prePushBazelCacheArgs},
		{name: "forced rbe", mode: "rbe", announce: announceHome, wantBazel: prePushBazelRBEArgs},
		{name: "forced rbe retains pin refusal", mode: "rbe", announce: announceHome, stalePin: true, wantCode: 2, wantText: []string{"GC_PREPUSH_SUITE=rbe refused"}},
		{name: "forced Go", mode: "go", wantMake: prePushMakeArgs, wantText: []string{"why: GC_PREPUSH_SUITE=go"}},
		{name: "unknown mode stays fatal", mode: "skip", wantCode: 2, wantText: []string{"GC_PREPUSH_SUITE"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newPrePushFixture(t)
			var runs string
			if !tc.noBazel {
				announce := tc.announce
				if announce == "" {
					announce = announceNone
				}
				runs, _ = f.withFakeBazel(t, announce)
			}
			if tc.stalePin {
				f.setMainPin(t, f.workerEnv, prePushPinOther)
			}
			if tc.noGo {
				writeDriftFile(t, filepath.Join(f.repo, ".bazelrc"), "test --test_env=PATH=/absent/pinned/go\n")
			}
			f.env = append(f.env, "GC_PREPUSH_SUITE="+tc.mode, "BAZEL_INFO_EXIT="+tc.infoExit)
			code, out := f.run(t, f.pushRefLine())
			if code != tc.wantCode {
				t.Errorf("exit = %d, want %d\n%s", code, tc.wantCode, out)
			}
			wantMake := tc.wantMake
			if tc.wantBazel != "" {
				wantMake = tc.wantBazel
			}
			if got := strings.TrimSpace(f.read(t, f.makeRuns)); got != wantMake {
				t.Errorf("make = %q, want %q\n%s", got, wantMake, out)
			}
			if runs != "" {
				if got := strings.TrimSpace(f.read(t, runs)); got != "" {
					t.Errorf("hook ran bazel directly instead of the Make owner: %q\n%s", got, out)
				}
			}
			assertGoFallbackAnnounced(t, out, tc.wantMake != "", "")
			for _, want := range tc.wantText {
				if !strings.Contains(out, want) {
					t.Errorf("output missing %q:\n%s", want, out)
				}
			}
		})
	}
}
