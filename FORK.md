# This fork

`marlon-costa-dc/gascity` is upstream `gastownhall/gascity` `main` plus one
bridge: gc linked against beads `v1.4.0-rc.4`, which upstream `main` does not
pin yet. It carries no product patch.

## The bridge

1. `upstream/test/beads-1.4.0-rc.4` — upstream's own adaptation of gc to beads
   1.4.0 (pins, bdflags inventory, schema-cursor pins, proxied-native lane,
   split-storage rows), replayed on `main`.
2. `upstream/bridge152/bdproxy1-no-plain-mysql` — gc never plain-MySQL-dials a
   bd 1.4 `BDPROXY1` data port and protects bd 1.4's Dolt child from the reaper.
3. `third_party/patches/beads_pure.patch` regenerated against the BUILD file
   gazelle writes for beads 1.4.0.
4. `.githooks/pre-push` skips the Go suite for preservation-only pushes
   (`refs/wip/checkpoint/`, `refs/heads/preserve/`, `refs/heads/wip/sweep-preserve/`).
   The Beads hook and ownership guard still run.

Nothing else may differ from `upstream/main`.

## Release

The RC Release workflow drafts `v<upstream base>-fc.N` from the integrated tip
with upstream's `.goreleaser.yml` and attests the checksums before publication.

## End of the fork

When upstream `main` pins beads ≥ 1.4, the host consumes the upstream gc
release and this repository is archived.
