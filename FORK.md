# This fork

<!-- Revision 2026-12-01.1; native build proof for burn during bd/gc pairing; Marlon Costa <marlon.costa@datacosmos.com.br>; Datacosmos. -->

This repository is a fork of its GitHub parent. Its integration branch (the
repository's default branch) tracks the parent's default branch, plus a small
set of fork plumbing and a few product patches. Fork releases are prereleases
named `vX.Y.Z-<label>.N`: `vX.Y.Z` is the newest upstream release the branch
contains, `<label>` is this fork's release label, and the tag annotation
records the upstream commit the release is built on.

## Policy

- **Product code equals upstream plus named patches.** `git diff $(git merge-base
  upstream/<branch> origin/<default-branch>) origin/<default-branch>` lists only
  fork plumbing (this file, `scripts/fork/`, the fork release workflow, the
  integration branch in workflow triggers) and the product patches below.
- **A product patch needs a reason.** Each one is developed on its own
  `feat/<slug>` branch from the integration branch, as one surgical commit that
  can become an upstream pull request, and exists only for a defect or need we
  hit at runtime with no upstream fix. Refactors, style changes and dead-code
  removal of upstream code go upstream, never here.
- **Upstream's own mechanisms come first.** Before patching, look for an
  existing configuration key, environment variable, extension point or
  upstream commit.

## Lane and language boundary

This fork integrates on `dc-use` (rig `gct` in the Gas City at `~/gc`). Every change
uses a dedicated worktree and a change branch cut from `origin/dc-use`, a PR against
`dc-use`, and `merge --no-ff`; never rebase or force-push (`~/agents` ADR-0036 and
`rules/coordination/flext-gascity-roe.md`). `main` only syncs upstream
(`gastownhall/gascity`) and is never a lane; upstream reaches `dc-use` by
`git merge --no-ff`. The `main` branch guidance above applies to upstream
contributions. Code here is idiomatic Go validated by this repository's root
Makefile and `TESTING.md`; no flext/Python facade rule applies.

## Sync with upstream

```bash
scripts/fork/fork.sh sync
```

`sync` does the following:
1. Fetches the parent's default branch and, when the integration branch does
   not contain it yet, creates `sync/<default-branch>-<upstream-branch>-<sha>`
   from the integration branch in a linked worktree next to the checkout.
2. Merges the upstream head into that lane with `git merge --no-ff`. Lanes
   integrate by merge, never by rebase or replay, so history keeps both sides.
   A conflict stops the script: resolve each one at its cause in the worktree,
   commit, and run the gates (`make check`, runtime proof, `make test`) before
   pushing.
3. Pushes the lane and opens a draft PR against the integration branch.

When the integration branch already contains the upstream head, `sync` prints
`already at upstream <branch> <sha>` and changes nothing.

## Release

After the PR is merged:

```bash
make fork-release
```

This tags the merged head as the next `<base>-<label>.N`, records the synced
upstream commit in the tag annotation, and pushes the tag. The fork release
workflow then builds a draft prerelease. Both release commands require the
checkout HEAD to equal the current integration head, with no tracked changes.
After the workflow succeeds and its artifacts are verified, publish that draft
from the same integrated, tagged checkout:

```bash
make fork-publish
```

## bd ↔ gc pairing

Use the official Beads release pinned by upstream. Keep the Go module,
`deps.env`, the command inventory and the Bazel archive on the same release.
Run `make check-gomod-replace` before tagging. On a BDPROXY1 endpoint the
native lane declines the open before dialing and routes reads through bd.
See [the proxy contract](engdocs/design/beads-proxied-local-default.md).

On split cities, the burn judge checks the whole dependency cascade before
calling bd. A matching command inventory cannot narrow that deletion scope.
