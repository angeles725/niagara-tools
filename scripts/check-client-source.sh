#!/usr/bin/env bash
# check-client-source.sh — is this module root the declared SOURCE OF TRUTH checkout?
#
# Sessions built and read from the wrong client checkout for weeks because "where is the current
# source" lived only in session memory. BUILD-STATE.md now declares, per module,
#   source_of_truth: <path>@<branch>@<commit>      (or `unknown`)
# and this helper compares a module root against it. It is the version-control half of the build
# preflight: toolbelt scripts never call version control (kit-links L2), so it lives in scripts/ and
# BUILD-LOOP.md §0.b runs it next to toolbelt/preflight.sh. Local refs only — never fetches (no network).
# [ev: retro client-source-of-truth Δ1] [ev: retro client-source-of-truth Δ2]
#
# Usage:
#   check-client-source.sh [--declared <path>@<branch>@<commit>|unknown] <module-root>
#   check-client-source.sh --build-state <BUILD-STATE.md> --module <MOD> <module-root>
#
# Checks (rows: PASS|WARN|FAIL  source-of-truth  <detail>):
#   WARN  module root not inside a git work tree (it cannot answer "which commit is on the station")
#   WARN  source_of_truth undeclared or `unknown` (honest, but unchecked)
#   FAIL  detached HEAD
#   FAIL  the work tree is not the declared <path> (its top level does not end in /<path>)
#   FAIL  the checked-out branch is not the declared <branch>
#   FAIL  the declared <commit> is not in this checkout, or HEAD is BEHIND it (stale checkout)
#   PASS  HEAD at the declared commit, or ahead of it (new local work — update the field at close)
#   WARN  HEAD behind its upstream tracking ref as of the LAST fetch (count named; nothing fetched)
#   A <branch> or <commit> of `unknown` skips that comparison.
#
# Exit: 0 no FAIL · 1 any FAIL · 2 usage (incl. a malformed declared value) · 3 environment
#       (module root missing, BUILD-STATE file missing or unreadable, git absent)
#
# Implementation: the Go module at <repo>/go (go/internal/checkclientsource; -h prints its usage.txt, the text of
# the header above). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds
# go/bin/check-client-source when the binary is missing or older than a Go source, then this script execs it.
# Needs `go` on PATH to build; no Go toolchain or a failed build is exit 3.
set -u

here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/.." && pwd)/go"
# shellcheck disable=SC1091  # sibling lib, resolved at runtime via here
. "$here/lib/cli.sh" || exit 3
cli_name check-client-source
[ -f "$GO_DIR/go-tool.sh" ] || die "$EXIT_PREREQ" "no Go module at $GO_DIR (go-tool.sh missing)"
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" check-client-source)" || exit "$EXIT_PREREQ"
exec "$BIN" "$@"
