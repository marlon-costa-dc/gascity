#!/usr/bin/env bash
# fork.sh — maintain this fork as upstream's default branch plus the fork delta.
#
#   scripts/fork/fork.sh sync                   merge upstream's default branch into
#                                               the integration branch and open the PR
#   scripts/fork/fork.sh release                tag the merged integration head as the
#                                               next fork prerelease (<base>-<label>.<N>)
#   scripts/fork/fork.sh publish                publish the draft at the integration head
#
# Every fact is derived, never configured: the upstream repository, its default
# branch and the integration branch come from GitHub (parent, default branches),
# the base is the newest upstream release already merged into the integration
# branch, and the fork label (fd, fc, ...) comes from this fork's own release
# tags. FORK.md documents the full cycle.
set -euo pipefail

die() {
	echo "fork.sh: $*" >&2
	exit 1
}

repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root"

# Resolve this fork from origin explicitly: with an "upstream" remote present,
# a bare `gh repo view` may pick the parent repository instead.
repo_json=$(gh repo view "$(git remote get-url origin)" --json nameWithOwner,parent,defaultBranchRef)
self=$(jq -r '.nameWithOwner' <<<"$repo_json")
upstream=$(jq -r 'if .parent then "\(.parent.owner.login)/\(.parent.name)" else "" end' <<<"$repo_json")
integration=$(jq -r '.defaultBranchRef.name' <<<"$repo_json")
[[ -n "$upstream" ]] || die "$self is not a fork on GitHub"
upstream_url="https://github.com/${upstream}.git"

release_re='^v[0-9]+\.[0-9]+\.[0-9]+$'
fork_re='^v[0-9]+\.[0-9]+\.[0-9]+-(f[a-z])\.?([0-9]+)$'

fetch_integration() {
	git fetch --no-tags origin "refs/heads/${integration}:refs/remotes/origin/${integration}"
}

fetch_upstream_tag() {
	git fetch --no-tags "$upstream_url" "refs/tags/$1:refs/tags/$1"
}

# Newest upstream release tag that is already an ancestor of the integration head.
current_base() {
	local head="$1" tag
	while read -r tag; do
		[[ "$tag" =~ $release_re ]] || continue
		git rev-parse -q --verify "refs/tags/${tag}^{commit}" >/dev/null || fetch_upstream_tag "$tag"
		if git merge-base --is-ancestor "$tag" "$head"; then
			echo "$tag"
			return 0
		fi
	done < <(gh release list -R "$upstream" --exclude-pre-releases --limit 100 --json tagName --jq '.[].tagName' | sort -rV)
	die "no upstream release of $upstream is an ancestor of origin/${integration}"
}

# The fork label (fd, fc, ...) used by this fork's existing release tags.
fork_label() {
	local tag
	while read -r tag; do
		if [[ "$tag" =~ $fork_re ]]; then
			echo "${BASH_REMATCH[1]}"
			return 0
		fi
	done < <(gh release list -R "$self" --limit 100 --json tagName --jq '.[].tagName')
	die "no fork release tag of $self matches vX.Y.Z-f<letter>[.]N"
}

cmd_sync() {
	fetch_integration
	local upstream_branch target short main_root lane worktree
	upstream_branch=$(gh repo view "$upstream" --json defaultBranchRef --jq .defaultBranchRef.name)
	git fetch --no-tags "$upstream_url" "refs/heads/${upstream_branch}:refs/remotes/upstream-sync/${upstream_branch}"
	target=$(git rev-parse "refs/remotes/upstream-sync/${upstream_branch}")
	if git merge-base --is-ancestor "$target" "origin/${integration}"; then
		echo "fork.sh: already at upstream ${upstream_branch} ${target}"
		return 0
	fi
	short=$(git rev-parse --short=9 "$target")
	main_root=$(dirname "$(git rev-parse --path-format=absolute --git-common-dir)")
	lane="sync/${integration}-${upstream_branch}-${short}"
	worktree="$(dirname "$main_root")/worktrees/$(basename "$main_root")-sync-${short}"

	# Lanes integrate by merge, never by replay: cut from the integration
	# branch and merge upstream in with --no-ff. A conflict stops here for
	# resolution at its cause in the worktree, followed by the gates.
	git worktree add -b "$lane" "$worktree" "origin/${integration}"
	git -C "$worktree" merge --no-ff "$target" \
		-m "merge upstream ${upstream_branch} ${short} into ${integration}" ||
		die "merge conflicts in ${worktree}: resolve them at their cause, commit, run the gates, then push ${lane}"
	git -C "$worktree" push -u origin "$lane"
	gh pr create -R "$self" --base "$integration" --head "$lane" --draft \
		--title "Merge upstream ${upstream_branch} ${short} into ${integration}" \
		--body "Merges upstream ${upstream_branch} ${target} into ${integration} with --no-ff. Created by scripts/fork/fork.sh sync; see FORK.md."
}

require_integration_head() {
	fetch_integration
	[[ "$(git rev-parse HEAD)" == "$(git rev-parse "origin/${integration}")" ]] ||
		die "checkout HEAD must equal origin/${integration}; integrate and validate before publishing"
	if ! git diff --quiet || ! git diff --cached --quiet; then
		die "tracked changes must be committed and integrated before publishing"
	fi
}

cmd_release() {
	require_integration_head
	local base label head n tag
	head=$(git rev-parse HEAD)
	base=$(current_base "$head")
	label=$(fork_label)
	n=0
	while read -r tag; do
		[[ "$tag" =~ ^${base}-${label}\.([0-9]+)$ ]] || continue
		if ((BASH_REMATCH[1] > n)); then
			n=${BASH_REMATCH[1]}
		fi
	done < <(git ls-remote --tags --refs origin "refs/tags/${base}-${label}.*" | sed 's#.*refs/tags/##')
	tag="${base}-${label}.$((n + 1))"
	local upstream_branch synced
	upstream_branch=$(gh repo view "$upstream" --json defaultBranchRef --jq .defaultBranchRef.name)
	git fetch --no-tags "$upstream_url" "refs/heads/${upstream_branch}:refs/remotes/upstream-sync/${upstream_branch}"
	synced=$(git merge-base "refs/remotes/upstream-sync/${upstream_branch}" "$head")
	echo "fork.sh: ${self} ${integration} ${head} = upstream ${upstream_branch} ${synced} + fork delta:"
	git diff --stat "$synced" "$head"
	git tag -a "$tag" -m "Fork release ${tag}: upstream ${upstream_branch} ${synced} (${base} line) + fork delta" "$head"
	git push origin "refs/tags/${tag}"
	echo "fork.sh: pushed ${tag}; the release workflow builds the draft"
}

cmd_publish() {
	require_integration_head
	local tag label
	tag=$(git describe --exact-match --tags HEAD) || die "integration HEAD has no release tag"
	label=$(fork_label)
	[[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+-${label}\.[0-9]+$ ]] ||
		die "integration HEAD must carry a ${label} fork release tag"
	local release
	release=$(gh release view "$tag" -R "$self" --json isDraft,assets)
	jq -e '.isDraft == true and (.assets | length > 0) and all(.assets[]; .state == "uploaded")' <<<"$release" >/dev/null ||
		die "$tag must be a draft release with uploaded assets"
	gh release edit "$tag" -R "$self" --draft=false --prerelease
}


case "${1:-}" in
sync) cmd_sync ;;
release) cmd_release ;;
publish) cmd_publish ;;
*) die "usage: fork.sh sync | release | publish" ;;
esac
