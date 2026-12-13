package scripts_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const stagedPathsLib = ".githooks/lib/staged-paths.sh"

// stagedPathsRepo runs git in a hermetic temp repository.
type stagedPathsRepo struct{ dir string }

func (r stagedPathsRepo) git(t *testing.T, allowFail bool, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil && !allowFail {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func (r stagedPathsRepo) write(t *testing.T, rel, content string) {
	t.Helper()
	writeTestFile(t, filepath.Join(r.dir, rel), content)
}

// stagedPaths sources the real helper and lists the staged Go paths.
func (r stagedPathsRepo) stagedPaths(t *testing.T) []string {
	t.Helper()
	lib := filepath.Join(repoRoot(t), stagedPathsLib)
	cmd := exec.Command("sh", "-c", `. "$1"; staged_paths ACM '*.go'`, "sh", lib)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("staged_paths: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
}

func newStagedPathsRepo(t *testing.T) stagedPathsRepo {
	t.Helper()
	r := stagedPathsRepo{dir: t.TempDir()}
	r.git(t, false, "init", "-q", "-b", "main")
	r.write(t, "shared.go", "package p\n// base\n")
	r.write(t, "mine.go", "package p\n")
	r.write(t, "gone.go", "package p\n// gone\n")
	r.write(t, "old name.go", "package p\n"+strings.Repeat("// renamed body\n", 20))
	r.write(t, "auto.go", "package p\n// top\n"+strings.Repeat("// pad\n", 10)+"// bottom\n")
	r.git(t, false, "add", "-A")
	r.git(t, false, "commit", "-q", "-m", "base")
	return r
}

func TestStagedPathsNonMergeListsFullStagedSet(t *testing.T) {
	r := newStagedPathsRepo(t)
	for i := range 5 {
		r.write(t, fmt.Sprintf("n%d.go", i), "package p\n")
	}
	r.write(t, "notes.txt", "not go\n")
	r.git(t, false, "add", "-A")
	got := strings.Join(r.stagedPaths(t), ",")
	if want := "n0.go,n1.go,n2.go,n3.go,n4.go"; got != want {
		t.Fatalf("staged_paths = %q, want %q", got, want)
	}
}

func TestStagedPathsMergeListsOnlyPathsDifferingFromBothParents(t *testing.T) {
	r := newStagedPathsRepo(t)
	r.git(t, false, "checkout", "-q", "-b", "theirs")
	for i := range 50 {
		r.write(t, fmt.Sprintf("incoming%d.go", i), "package p\n")
	}
	r.write(t, "shared.go", "package p\n// theirs\n")
	r.git(t, false, "rm", "-q", "gone.go")
	r.git(t, false, "mv", "old name.go", "new name.go")
	r.write(t, "auto.go", "package p\n// top theirs\n"+strings.Repeat("// pad\n", 10)+"// bottom\n")
	r.git(t, false, "add", "-A")
	r.git(t, false, "commit", "-q", "-m", "theirs")
	r.git(t, false, "checkout", "-q", "main")
	r.write(t, "shared.go", "package p\n// ours\n")
	r.write(t, "mine.go", "package p\n// ours\n")
	r.write(t, "auto.go", "package p\n// top\n"+strings.Repeat("// pad\n", 10)+"// bottom ours\n")
	r.git(t, false, "add", "-A")
	r.git(t, false, "commit", "-q", "-m", "ours")

	// shared.go conflicts and is hand-resolved to content matching neither
	// parent; auto.go merges cleanly from both sides, so it also differs from
	// both parents and is listed. Everything else came from one parent only.
	// a hand-added path with a space: differs from both parents.
	r.git(t, true, "merge", "--no-commit", "--no-ff", "theirs")
	r.write(t, "shared.go", "package p\n// resolved\n")
	// Distinct content keeps git from pairing it with the deleted gone.go as a
	// rename, which the ACM filter would drop.
	r.write(t, "a b.go", "package q\n// space in the name\nfunc spaced() {}\n")
	r.git(t, false, "add", "shared.go", "a b.go")

	if _, err := os.Stat(filepath.Join(r.dir, ".git", "MERGE_HEAD")); err != nil {
		t.Fatalf("merge not in progress: %v", err)
	}
	if n := len(strings.Fields(r.git(t, false, "diff", "--cached", "--name-only", "--diff-filter=ACM", "--", "*.go"))); n < 50 {
		t.Fatalf("fixture invalid: staged diff against HEAD has %d Go paths, want the incoming 50+", n)
	}
	got := strings.Join(r.stagedPaths(t), ",")
	if want := "a b.go,auto.go,shared.go"; got != want {
		t.Fatalf("staged_paths during merge = %q, want %q", got, want)
	}
}

// The hook, lint-changed and fmt-staged must all select paths through the
// helper; reverting any call site to a bare `git diff --cached` fails here.
func TestStagedPathsHelperIsUsedByEveryCaller(t *testing.T) {
	root := repoRoot(t)
	hook := readFile(t, root, ".githooks/pre-commit")
	if n := strings.Count(hook, "=$(staged_paths ACM "); n != 5 {
		t.Errorf("pre-commit calls staged_paths %d times, want 5", n)
	}
	if strings.Contains(hook, "git diff --cached --name-only") {
		t.Error("pre-commit still lists staged paths with a bare git diff --cached")
	}
	mk := readFile(t, root, "Makefile")
	for _, want := range []string{"staged_paths ACMRT '*.go'", "staged_paths ACM '*.go'"} {
		if !strings.Contains(mk, want) {
			t.Errorf("Makefile does not call %q", want)
		}
	}
}
