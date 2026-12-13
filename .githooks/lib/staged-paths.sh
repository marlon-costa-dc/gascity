# shellcheck shell=sh
# staged_paths FILTER [PATHSPEC...] lists the staged paths whose status matches
# the git --diff-filter letters in FILTER, restricted to the pathspecs.
#
# During a merge the index differs from HEAD by everything the other parent
# brought in, and that work was already validated on its own branch. So while
# MERGE_HEAD exists only the paths that differ from BOTH parents are listed:
# the hand resolutions and edits the merge commit itself introduces. Outside a
# merge this is exactly `git diff --cached --name-only --diff-filter=FILTER`.
#
# POSIX sh on purpose: the Makefile sources it from /bin/sh recipes too.
staged_paths() {
	staged_paths_filter=$1
	shift
	if git rev-parse -q --verify MERGE_HEAD >/dev/null 2>&1; then
		staged_paths_ours=$(git diff --cached --name-only --diff-filter="$staged_paths_filter" HEAD -- "$@") || return
		staged_paths_theirs=$(git diff --cached --name-only --diff-filter="$staged_paths_filter" MERGE_HEAD -- "$@") || return
		printf '%s\n%s\n' "$staged_paths_ours" "$staged_paths_theirs" | sed '/^$/d' | LC_ALL=C sort | uniq -d
	else
		git diff --cached --name-only --diff-filter="$staged_paths_filter" -- "$@"
	fi
}
