#!/usr/bin/env bash
# Resolves the source the bd "current" cell builds from, as GITHUB_OUTPUT
# lines: repo=<clone URL>, ref=<commit or tag>, ver=<declared version>.
#
set -euo pipefail

deps_env="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)/deps.env"
value() { sed -n "s/^$1=//p" "$deps_env"; }

ref="$(value BD_CURRENT_REF)"
ver="$(value BD_CURRENT_VERSION)"
if [[ -z "$ref" || -z "$ver" ]]; then
  echo "::error::BD_CURRENT_REF/BD_CURRENT_VERSION missing or empty in deps.env" >&2
  exit 1
fi
repo="https://github.com/gastownhall/beads"

echo "repo=$repo"
echo "ref=$ref"
echo "ver=$ver"
