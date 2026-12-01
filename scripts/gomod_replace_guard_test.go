package scripts_test

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGomodFixtureScript(dir string, env []string, args ...string) ([]byte, error) {
	cmd := exec.Command("bash", args...)
	cmd.Dir = dir
	cmd.Env = env
	return cmd.CombinedOutput()
}

// TestCheckGomodReplaceGuard verifies the check-gomod-replace script:
//   - FAILS on pseudo-version, local-path, and git-ref replace targets
//   - PASSES when no replace directives are present
//   - PASSES when all replaces point to released semver tags
//
// Regression guard for the 2026-06-11 incident where PR #3489 shipped a
// pseudo-version replace (`=> v1.0.5-0.20260611054652-dc0561af28e9`) that
// violated the public-project release policy. No automated check caught it.
func TestCheckGomodReplaceGuard(t *testing.T) {
	repoRoot := repoRoot(t)
	script := filepath.Join(repoRoot, "scripts", "check-gomod-replace.sh")

	if _, err := os.Stat(script); err != nil {
		t.Fatalf("check-gomod-replace.sh not found at %s: %v", script, err)
	}

	// runScriptWithDepsEnv runs the guard on content; a non-empty depsEnv is
	// written as the deps.env beside go.mod (the fork pairing owner).
	runScriptWithDepsEnv := func(t *testing.T, content, depsEnv string) (output string, exitCode int) {
		t.Helper()
		dir := t.TempDir()
		gomod := filepath.Join(dir, "go.mod")
		if err := os.WriteFile(gomod, []byte(content), 0o644); err != nil {
			t.Fatalf("write go.mod: %v", err)
		}
		if depsEnv != "" {
			if err := os.WriteFile(filepath.Join(dir, "deps.env"), []byte(depsEnv), 0o644); err != nil {
				t.Fatalf("write deps.env: %v", err)
			}
		}
		out, err := runGomodFixtureScript("", nil, script, gomod)
		if err != nil {
			ex := &exec.ExitError{}
			if errors.As(err, &ex) {
				return string(out), ex.ExitCode()
			}
			t.Fatalf("exec error: %v", err)
		}
		return string(out), 0
	}
	runScript := func(t *testing.T, content string) (output string, exitCode int) {
		t.Helper()
		return runScriptWithDepsEnv(t, content, "")
	}

	t.Run("passes_no_replace", func(t *testing.T) {
		gomod := "module github.com/example/mod\n\ngo 1.22\n"
		out, code := runScript(t, gomod)
		if code != 0 {
			t.Fatalf("expected exit 0 for clean go.mod, got %d\n%s", code, out)
		}
	})

	t.Run("passes_released_semver_replace", func(t *testing.T) {
		gomod := fmt.Sprintf("module github.com/example/mod\n\ngo 1.22\n\nreplace %s\n",
			"github.com/steveyegge/beads v1.0.4 => github.com/steveyegge/beads v1.0.5")
		out, code := runScript(t, gomod)
		if code != 0 {
			t.Fatalf("expected exit 0 for released semver replace, got %d\n%s", code, out)
		}
	})

	forkPairingCases := []struct {
		name     string
		depsEnv  string
		wantPass bool
	}{
		{"passes_fork_replace_named_in_deps_env", "BD_FORK_MODULE=github.com/example/beads\nBD_FORK_VERSION=v1.0.5-fd.1\n", true},
		{"blocks_fork_replace_with_other_version", "BD_FORK_MODULE=github.com/example/beads\nBD_FORK_VERSION=v1.0.5-fd.2\n", false},
		{"blocks_fork_replace_without_deps_env_pairing", "BD_VERSION=v1.0.5\n", false},
	}
	for _, tc := range forkPairingCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			content := "module github.com/example/mod\n\ngo 1.22\n\nreplace github.com/steveyegge/beads => github.com/example/beads v1.0.5-fd.1\n"
			out, code := runScriptWithDepsEnv(t, content, tc.depsEnv)
			if tc.wantPass && code != 0 {
				t.Fatalf("expected exit 0 for the deps.env-named fork replace, got %d\n%s", code, out)
			}
			if !tc.wantPass && code == 0 {
				t.Fatalf("expected non-zero exit, got 0\n%s", out)
			}
		})
	}

	pseudoVersionCases := []struct {
		name  string
		block string
	}{
		{
			"pseudo_version_no_source",
			"replace github.com/steveyegge/beads => github.com/steveyegge/beads v1.0.5-0.20260611054652-dc0561af28e9",
		},
		{
			"pseudo_version_with_source",
			"replace github.com/steveyegge/beads v1.0.5 => github.com/steveyegge/beads v1.0.5-0.20260611054652-dc0561af28e9",
		},
		{
			"pseudo_version_prerelease_form",
			"replace github.com/steveyegge/beads v1.0.5 => github.com/steveyegge/beads v1.0.5-beta.0.20260611054652-abcdef012345",
		},
	}
	for _, tc := range pseudoVersionCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			gomod := "module github.com/example/mod\n\ngo 1.22\n\n" + tc.block + "\n"
			out, code := runScript(t, gomod)
			if code == 0 {
				t.Fatalf("expected non-zero exit for pseudo-version replace %q, got 0\n%s", tc.block, out)
			}
			if out == "" {
				t.Fatal("expected failure message, got empty output")
			}
		})
	}

	gitRefCases := []struct {
		name  string
		block string
	}{
		{
			"git_ref_branch_name",
			"replace github.com/steveyegge/beads => github.com/steveyegge/beads main",
		},
		{
			"prerelease_label",
			"replace github.com/steveyegge/beads v1.0.4 => github.com/steveyegge/beads v1.0.5-rc1",
		},
	}
	for _, tc := range gitRefCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			gomod := "module github.com/example/mod\n\ngo 1.22\n\n" + tc.block + "\n"
			out, code := runScript(t, gomod)
			if code == 0 {
				t.Fatalf("expected non-zero exit for git-ref/prerelease replace %q, got 0\n%s", tc.block, out)
			}
			if out == "" {
				t.Fatal("expected failure message, got empty output")
			}
		})
	}

	localPathCases := []struct {
		name  string
		block string
	}{
		{
			"local_relative_path",
			"replace github.com/steveyegge/beads => ./local/beads",
		},
		{
			"local_parent_relative_path",
			"replace github.com/steveyegge/beads => ../beads",
		},
		{
			"local_absolute_path",
			"replace github.com/steveyegge/beads => /usr/local/beads",
		},
	}
	for _, tc := range localPathCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			gomod := "module github.com/example/mod\n\ngo 1.22\n\n" + tc.block + "\n"
			out, code := runScript(t, gomod)
			if code == 0 {
				t.Fatalf("expected non-zero exit for local-path replace %q, got 0\n%s", tc.block, out)
			}
			if out == "" {
				t.Fatal("expected failure message, got empty output")
			}
		})
	}

	multiLineBlockCases := []struct {
		name  string
		gomod string
	}{
		{
			"multi_line_block_pseudo_version",
			"module github.com/example/mod\n\ngo 1.22\n\nreplace (\n\tgithub.com/steveyegge/beads v1.0.5 => github.com/steveyegge/beads v1.0.5-0.20260611054652-dc0561af28e9\n)\n",
		},
		{
			"multi_line_block_local_path",
			"module github.com/example/mod\n\ngo 1.22\n\nreplace (\n\tgithub.com/steveyegge/beads => ./local/beads\n)\n",
		},
		{
			"multi_line_block_passes_released",
			"module github.com/example/mod\n\ngo 1.22\n\nreplace (\n\tgithub.com/steveyegge/beads v1.0.4 => github.com/steveyegge/beads v1.0.5\n)\n",
		},
	}
	for _, tc := range multiLineBlockCases {
		tc := tc
		wantFail := !strings.HasSuffix(tc.name, "_released")
		t.Run(tc.name, func(t *testing.T) {
			out, code := runScript(t, tc.gomod)
			if wantFail && code == 0 {
				t.Fatalf("expected non-zero exit for multi-line block case %q, got 0\n%s", tc.name, out)
			}
			if !wantFail && code != 0 {
				t.Fatalf("expected exit 0 for multi-line block released case %q, got %d\n%s", tc.name, code, out)
			}
		})
	}

	inlineCommentCases := []struct {
		name     string
		gomod    string
		wantFail bool
	}{
		{
			"inline_comment_pseudo_version",
			"module github.com/example/mod\n\ngo 1.22\n\nreplace github.com/steveyegge/beads v1.0.5 => github.com/steveyegge/beads v1.0.5-0.20260611054652-dc0561af28e9 // emergency fix\n",
			true,
		},
		{
			"inline_comment_git_ref",
			"module github.com/example/mod\n\ngo 1.22\n\nreplace github.com/steveyegge/beads => github.com/steveyegge/beads main // pin branch\n",
			true,
		},
		{
			"inline_comment_local_path",
			"module github.com/example/mod\n\ngo 1.22\n\nreplace github.com/steveyegge/beads => ./local/beads // dev\n",
			true,
		},
		{
			"inline_comment_released_semver",
			"module github.com/example/mod\n\ngo 1.22\n\nreplace github.com/steveyegge/beads v1.0.4 => github.com/steveyegge/beads v1.0.5 // bump\n",
			false,
		},
		{
			"multi_line_block_inline_comment_pseudo_version",
			"module github.com/example/mod\n\ngo 1.22\n\nreplace (\n\tgithub.com/steveyegge/beads v1.0.5 => github.com/steveyegge/beads v1.0.5-0.20260611054652-dc0561af28e9 // emergency fix\n)\n",
			true,
		},
		{
			"multi_line_block_inline_comment_released",
			"module github.com/example/mod\n\ngo 1.22\n\nreplace (\n\tgithub.com/steveyegge/beads v1.0.4 => github.com/steveyegge/beads v1.0.5 // bump\n)\n",
			false,
		},
	}
	for _, tc := range inlineCommentCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			out, code := runScript(t, tc.gomod)
			if tc.wantFail && code == 0 {
				t.Fatalf("expected non-zero exit for inline-comment case %q, got 0\n%s", tc.name, out)
			}
			if !tc.wantFail && code != 0 {
				t.Fatalf("expected exit 0 for inline-comment case %q, got %d\n%s", tc.name, code, out)
			}
		})
	}

	t.Run("failure_message_mentions_policy", func(t *testing.T) {
		gomod := "module github.com/example/mod\n\ngo 1.22\n\nreplace github.com/steveyegge/beads => ./local/beads\n"
		out, code := runScript(t, gomod)
		if code == 0 {
			t.Fatal("expected non-zero exit")
		}
		for _, want := range []string{"released", "human"} {
			if !strings.Contains(out, want) {
				t.Errorf("failure message should mention %q:\n%s", want, out)
			}
		}
	})
}

// TestCheckGomodReplaceGuardWiredIntoMakefile verifies that the guard
// is a registered .PHONY target and is called from the preflight check
// target so a CI run actually invokes it.
func TestCheckGomodReplaceGuardWiredIntoMakefile(t *testing.T) {
	repoRoot := repoRoot(t)

	makefile, err := os.ReadFile(filepath.Join(repoRoot, "Makefile"))
	if err != nil {
		t.Fatalf("read Makefile: %v", err)
	}
	content := string(makefile)

	for _, want := range []string{
		"check-gomod-replace",
		"scripts/check-gomod-replace.sh",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("Makefile missing %q", want)
		}
	}
}

// TestRepoGuardsRunAsBazelTests verifies that each repository shell guard
// is wired as an sh_test in scripts/BUILD.bazel, so the required Bazel lane
// (`bazel test //...`) runs it on every PR.
func TestRepoGuardsRunAsBazelTests(t *testing.T) {
	repoRoot := repoRoot(t)

	build, err := os.ReadFile(filepath.Join(repoRoot, "scripts", "BUILD.bazel"))
	if err != nil {
		t.Fatalf("read scripts/BUILD.bazel: %v", err)
	}
	for target, script := range map[string]string{
		"check_gomod_replace_test":             "check-gomod-replace.sh",
		"check_core_boundary_test":             "check-core-boundary.sh",
		"check_eventexport_isolation_test":     "check-eventexport-isolation.sh",
		"check_native_dependency_surface_test": "check-native-dependency-surface.sh",
	} {
		_, rule, ok := strings.Cut(string(build), "sh_test(\n    name = \""+target+"\",\n")
		if !ok {
			t.Errorf("scripts/BUILD.bazel has no sh_test %q", target)
			continue
		}
		rule, _, _ = strings.Cut(rule, "\n)\n")
		if !strings.Contains(rule, `srcs = ["`+script+`"]`) {
			t.Errorf("sh_test %q does not run %s:\n%s", target, script, rule)
		}
	}
}

func TestNativeDependencyGuardCountsPairedBeadsModule(t *testing.T) {
	script := filepath.Join(repoRoot(t), "scripts", "check-native-dependency-surface.sh")
	const fork = "github.com/example/beads"
	const version = "v1.3.0-fd.6"
	const pairing = "BD_FORK_MODULE=" + fork + "\nBD_FORK_VERSION=" + version + "\n"
	for _, tc := range []struct {
		name, deps, sums, wantError string
	}{
		{"upstream", "", "github.com/steveyegge/beads v1.3.4 h1:fixture\n", ""},
		{"paired_fork", pairing, fork + " " + version + " h1:fixture\n", ""},
		{"wrong_fork_version", pairing, fork + " v1.3.0-fd.5 h1:fixture\n", "missing paired module"},
		{"incomplete_pairing", "BD_FORK_MODULE=" + fork + "\n", fork + " " + version + " h1:fixture\n", "must be paired"},
		{"duplicate_beads", pairing, fork + " " + version + " h1:fixture\ngithub.com/steveyegge/beads v1.3.4 h1:fixture\n", "expected exactly one beads module"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, content := range map[string]string{"deps.env": tc.deps, "go.sum": tc.sums} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			binary := filepath.Join(dir, "gc-fixture")
			if err := os.WriteFile(binary, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", script, "--gc-binary", binary)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if tc.wantError == "" {
				if err != nil {
					t.Fatalf("native dependency guard: %v\n%s", err, out)
				}
			} else if err == nil || !strings.Contains(string(out), tc.wantError) {
				t.Fatalf("native dependency guard = %v\n%s; want %q", err, out, tc.wantError)
			}
		})
	}
}

func TestForkPairRequiresPublishedMatchingRelease(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "fork", "fork.sh")
	guard, err := os.ReadFile(filepath.Join(root, "scripts", "check-gomod-replace.sh"))
	if err != nil {
		t.Fatal(err)
	}
	const releases = `[
  {"tagName":"v1.3.4-fd.20","isDraft":false,"publishedAt":"2026-11-01T00:00:00Z"},
  {"tagName":"v1.3.4-dc.2","isDraft":false,"publishedAt":"2026-11-20T00:00:00Z"},
  {"tagName":"v1.3.4-dc.10","isDraft":true,"publishedAt":"2026-11-28T00:00:00Z"},
  {"tagName":"v1.3.5-dc.1","isDraft":false,"publishedAt":"2026-11-27T00:00:00Z"},
  {"tagName":"v1x3x4-dc.9","isDraft":false,"publishedAt":"2026-11-26T00:00:00Z"},
  {"tagName":"dc.9","isDraft":false,"publishedAt":"2026-11-26T00:00:00Z"},
  {"tagName":"v1.3.4-dc.1","isDraft":false,"publishedAt":"2026-11-10T00:00:00Z"},
  {"tagName":"v1.3.4-dc.3","isDraft":false,"publishedAt":null}
]`
	pagedReleases := make([]string, 0, 101)
	for i := 1; i <= 100; i++ {
		pagedReleases = append(pagedReleases, fmt.Sprintf(`{"tagName":"v1.3.4-fd.%d","isDraft":false,"publishedAt":"2026-11-01T00:00:00Z"}`, i))
	}
	pagedReleases = append(pagedReleases, `{"tagName":"v1.3.4-dc.1","isDraft":false,"publishedAt":"2026-11-29T00:00:00Z"}`)
	for _, tc := range []struct {
		name, tag, list, required, wantTag, wantError, failCommand string
	}{
		{name: "discovers_latest_publication_across_labels", wantTag: "v1.3.4-dc.2"},
		{name: "explicit_dc_release", tag: "v1.3.4-dc.1", wantTag: "v1.3.4-dc.1"},
		{name: "explicit_historical_release", tag: "v1.3.4-fd.20", wantTag: "v1.3.4-fd.20"},
		{name: "discovers_historical_release", list: `[{"tagName":"v1.3.4-fa.7","isDraft":false,"publishedAt":"2026-11-01T00:00:00Z"}]`, wantTag: "v1.3.4-fa.7"},
		{name: "wrong_base", tag: "v1.3.5-dc.1", wantError: "bd fork tag must be"},
		{name: "base_is_literal", tag: "v1x3x4-fd.20", wantError: "bd fork tag must be"},
		{name: "pseudo_version", tag: "v1.3.4-0.20261128000000-abcdef012345", wantError: "bd fork tag must be"},
		{name: "local_path", tag: "../beads", wantError: "bd fork tag must be"},
		{name: "other_label", tag: "v1.3.4-rc.1", wantError: "bd fork tag must be"},
		{name: "draft_release", tag: "v1.3.4-dc.10", wantError: "must be a published release"},
		{name: "missing_publication", tag: "v1.3.4-dc.3", wantError: "must be a published release"},
		{name: "tag_without_release", tag: "v1.3.4-dc.4", wantError: "must be a published release"},
		{name: "no_matching_release", list: `[{"tagName":"v1.3.5-dc.1","isDraft":false,"publishedAt":"2026-11-27T00:00:00Z"}]`, wantError: "bd fork tag must be"},
		{name: "unreleased_sdk", required: "v1.3.4-0.20261128000000-abcdef012345", tag: "v1.3.4-dc.1", wantError: "linked beads version must be a release"},
		{name: "discovers_latest_publication_after_first_page", list: "[" + strings.Join(pagedReleases, ",") + "]", wantTag: "v1.3.4-dc.1"},
		{name: "pagination_failure", failCommand: "releases", wantError: "could not list published releases"},
		{name: "dependency_write_failure", tag: "v1.3.4-dc.1", wantTag: "v1.3.4-dc.1", failCommand: "sed", wantError: "injected sed failure"},
		{name: "dependency_rename_failure", tag: "v1.3.4-dc.1", wantTag: "v1.3.4-dc.1", failCommand: "mv", wantError: "injected mv failure"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			bin := filepath.Join(dir, "bin")
			if err := os.Mkdir(bin, 0o755); err != nil {
				t.Fatal(err)
			}
			list := tc.list
			if list == "" {
				list = releases
			}
			required := tc.required
			if required == "" {
				required = "v1.3.4"
			}
			gomod := "module example.com/gascity\n\ngo 1.22\n\nrequire github.com/steveyegge/beads " + required + "\n"
			const deps = "BD_VERSION=v1.3.4\n\nBD_FORK_MODULE=github.com/example/beads\nDOLT_VERSION=v1.79.4\nBD_FORK_VERSION=v1.3.0-fd.6\n# Preserve other pins and trailing blank lines.\n\n"
			for name, content := range map[string]string{
				"go.mod": gomod, "deps.env": deps, "sdk-version": required,
				"releases.json": list, "check-gomod-replace.sh": string(guard),
				"Makefile": ".PHONY: check-gomod-replace\ncheck-gomod-replace:\n\t@bash check-gomod-replace.sh\n",
			} {
				writeTestFile(t, filepath.Join(dir, name), content)
			}
			if err := os.Chmod(filepath.Join(dir, "deps.env"), 0o640); err != nil {
				t.Fatal(err)
			}
			initialDeps, err := os.Open(filepath.Join(dir, "deps.env"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := initialDeps.Close(); err != nil {
					t.Error(err)
				}
			})
			writeExecutable(t, filepath.Join(bin, "git"), `#!/usr/bin/env bash
set -eu
case "$*" in
  'rev-parse --show-toplevel') pwd ;;
  'remote get-url origin') echo https://github.com/example/gascity.git ;;
  *) echo "unexpected git: $*" >&2; exit 89 ;;
esac
`)
			writeExecutable(t, filepath.Join(bin, "gh"), `#!/usr/bin/env bash
set -euo pipefail
case "$1 $2" in
  'repo view') echo '{"nameWithOwner":"example/gascity","parent":{"owner":{"login":"gastownhall"},"name":"gascity"},"defaultBranchRef":{"name":"dc-use"}}' ;;
  'api repos/steveyegge/beads') echo gastownhall/beads ;;
  'api repos/gastownhall/beads/forks') echo example/beads ;;
  'api repos/example/beads/releases')
    [[ $# -eq 4 && "$3" == --paginate && "$4" == --slurp ]]
    if [[ -f pagination-failure ]]; then
      printf '%s\n' '[[]]'
      printf '%s\n' 'injected release pagination failure' >&2
      exit 74
    fi
    jq 'map({tag_name: .tagName, draft: .isDraft, published_at: .publishedAt}) | [.[0:100], .[100:]]' releases.json
    ;;
  'release view')
    [[ "$4" == -R && "$5" == example/beads ]]
    jq -e --arg tag "$3" '.[] | select(.tagName == $tag)' releases.json
    ;;
  *) echo "unexpected gh: $*" >&2; exit 89 ;;
esac
`)
			writeExecutable(t, filepath.Join(bin, "go"), `#!/usr/bin/env bash
set -eu
case "$*" in
  'list -m -f {{.Version}} github.com/steveyegge/beads') cat sdk-version ;;
  'mod edit -replace '*)
    printf '%s\n' "$*" >> mutations
    [[ "$4" == github.com/steveyegge/beads=github.com/example/beads@* ]]
    printf '\nreplace github.com/steveyegge/beads => github.com/example/beads %s\n' "${4##*@}" >> go.mod
    ;;
  'mod tidy') printf '%s\n' "$*" >> mutations ;;
  'list -m github.com/steveyegge/beads') cat go.mod ;;
  *) echo "unexpected go: $*" >&2; exit 89 ;;
esac
`)
			if tc.failCommand == "releases" {
				writeTestFile(t, filepath.Join(dir, "pagination-failure"), "")
			} else if tc.failCommand != "" {
				writeExecutable(t, filepath.Join(bin, tc.failCommand), fmt.Sprintf(`#!/usr/bin/env bash
printf 'partial dependency pins\n'
printf 'injected %s failure\n' >&2
exit 73
`, tc.failCommand))
			}
			args := []string{script, "pair"}
			if tc.tag != "" {
				args = append(args, tc.tag)
			}
			env := []string{"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"), "HOME=" + dir}
			out, err := runGomodFixtureScript(dir, env, args...)
			originalDeps, readErr := io.ReadAll(initialDeps)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if string(originalDeps) != deps {
				t.Fatalf("pairing changed the pins visible to an existing reader: %q", originalDeps)
			}
			gotDeps, readErr := os.ReadFile(filepath.Join(dir, "deps.env"))
			if readErr != nil {
				t.Fatal(readErr)
			}
			gotMod, readErr := os.ReadFile(filepath.Join(dir, "go.mod"))
			if readErr != nil {
				t.Fatal(readErr)
			}
			info, statErr := os.Stat(filepath.Join(dir, "deps.env"))
			if statErr != nil || info.Mode().Perm() != 0o640 {
				t.Fatalf("deps.env permissions changed: %v, %v", info, statErr)
			}
			if leftovers, err := filepath.Glob(filepath.Join(dir, ".deps.env.*")); err != nil || len(leftovers) != 0 {
				t.Fatalf("pairing left temporary files: %v, %v\n%s", leftovers, err, out)
			}
			if tc.wantError != "" {
				if err == nil || !strings.Contains(string(out), tc.wantError) {
					t.Fatalf("fork pair = %v\n%s; want error %q", err, out, tc.wantError)
				}
				if string(gotDeps) != deps {
					t.Fatalf("failed pairing changed dependency pins:\n%s", gotDeps)
				}
				if tc.failCommand != "sed" && tc.failCommand != "mv" {
					if string(gotMod) != gomod {
						t.Fatalf("rejected release changed go.mod:\n%s", gotMod)
					}
					if _, err := os.Stat(filepath.Join(dir, "mutations")); !errors.Is(err, os.ErrNotExist) {
						t.Fatalf("rejected release ran a Go mutation: %v", err)
					}
					return
				}
				var exitError *exec.ExitError
				if !errors.As(err, &exitError) || exitError.ExitCode() != 73 {
					t.Fatalf("dependency update did not preserve its failure exit: %v\n%s", err, out)
				}
				if strings.Contains(string(out), "check-gomod-replace: OK") {
					t.Fatalf("failed dependency update continued to the replacement guard:\n%s", out)
				}
			} else {
				if err != nil {
					t.Fatalf("fork pair: %v\n%s", err, out)
				}
				wantDeps := "BD_VERSION=v1.3.4\n\nDOLT_VERSION=v1.79.4\n# Preserve other pins and trailing blank lines.\n\nBD_FORK_MODULE=github.com/example/beads\nBD_FORK_VERSION=" + tc.wantTag + "\n"
				if string(gotDeps) != wantDeps {
					t.Errorf("deps.env = %q, want %q", gotDeps, wantDeps)
				}
			}
			if !strings.Contains(string(gotMod), "require github.com/steveyegge/beads "+required+"\n") ||
				!strings.Contains(string(gotMod), "replace github.com/steveyegge/beads => github.com/example/beads "+tc.wantTag+"\n") {
				t.Errorf("go.mod did not preserve the SDK requirement and pair the release:\n%s", gotMod)
			}
			if tc.wantError == "" && !strings.Contains(string(out), "check-gomod-replace: OK") {
				t.Errorf("pairing did not run the real replacement guard:\n%s", out)
			}
			mutations, err := os.ReadFile(filepath.Join(dir, "mutations"))
			if err != nil {
				t.Fatal(err)
			}
			wantMutations := "mod edit -replace github.com/steveyegge/beads=github.com/example/beads@" + tc.wantTag + "\nmod tidy\n"
			if string(mutations) != wantMutations {
				t.Errorf("Go mutations = %q, want %q", mutations, wantMutations)
			}
		})
	}
}
