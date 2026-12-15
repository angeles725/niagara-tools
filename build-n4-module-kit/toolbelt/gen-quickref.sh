#!/usr/bin/env bash
# gen-quickref.sh — generates the one-page quick-reference cards, quickref/<kind>.md, from BUILD-LOOP.md, the lint
# headers (the lint index), the types/ guides and the scaffold output (issue #1575).
#
# The cards ARE committed, so a PR that changes a lint, a guide or BUILD-LOOP.md leaves them stale without failing:
# the drift is advisory (ci-local WARNs, CI and pre-push do not fail on it). The PR that wants the cards current runs
# this script and commits the result; `--check` lists every card that is missing, stale or has no kind.
#
# Usage: gen-quickref.sh [--check] [<kit-root>]     (default kit root: this script's ../)
# Exits: 0 cards written / all current under --check · 1 --check found a stale, missing or unknown card (nothing
#        written) · 2 usage (an unknown option, a second root) · 3 environment, a kit without BUILD-LOOP.md or toolbelt/, no Go toolchain or a failed build
# VCS-free by design (kit-links L2). Deterministic: no timestamps.
set -u

# readlink -f: resolve a symlinked copy of this file to the real kit, so ../../go exists.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'gen-quickref: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" quickref)" || exit 3
QUICKREF_DEFAULT_ROOT="$(cd "$here/.." && pwd)" exec "$BIN" "$@"
