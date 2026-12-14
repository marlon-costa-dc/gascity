package main

import (
	"path/filepath"
	"testing"
)

func TestGitCommonDirRootMapsLinkedWorktree(t *testing.T) {
	root := t.TempDir()
	mustGit(t, root, "init", "-q")
	mustGit(t, root, "commit", "-q", "--allow-empty", "-m", "init")
	worktree := filepath.Join(t.TempDir(), "linked")
	mustGit(t, root, "worktree", "add", "-q", "--detach", worktree)

	want, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := gitCommonDirRoot(worktree); got != want {
		t.Fatalf("gitCommonDirRoot(%q) = %q, want %q", worktree, got, want)
	}
}

func TestGitCommonDirRootEmptyOutsideRepository(t *testing.T) {
	if got := gitCommonDirRoot(t.TempDir()); got != "" {
		t.Fatalf("gitCommonDirRoot(non-repo) = %q, want empty", got)
	}
}
