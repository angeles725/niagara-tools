#!/usr/bin/env bash
# lint-subscribe-in-loop.sh — WARNs a subscribe( call inside a loop whose iteration count nothing caps.
#
# Each BOX session is a broker with its own subscribers (corpus B1271 §1271.3.3), so a servlet or reader that subscribes
# every component it finds costs N sessions x N components subscribers: a load that grows with the data and the users, not
# with the module. lint-subscribe-without-unsubscribe and lint-subscribe-js check the leak, not the size.
# A loop is a for, a while, a do or a forEach( call. It is capped when its header bounds it (a comparison with a
# number, an UPPER_CASE constant or a name that holds max, limit, cap or bound; a limit(, subList( or min( call), when
# its body holds an `if` on such a comparison that breaks, continues or returns, or when a
# `// subscribe-bound: <reason>` comment stands on the loop's or the call's line or on the comment line above it
# (the upper bound of what the servlet or reader subscribes, stated where the lint can see it). A call under several
# loops is judged against each. A single subscribe( outside a loop is never judged; a callee in another class is not followed.
# WARN only, never FAIL. Source is read as the sibling lints read it (go/internal/javasrc, comments stripped, literals one
# token). [ev: issue #1207] [ev: corpus B1474 §1474.7 K10] [ev: corpus B1271 §1271.3.3]
#
# Implementation: rule package go/internal/lint/rules/subscribeloop on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-subscribe-in-loop <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-subscribe-in-loop.sh [--strict] <src-root>...
#   Row:  WARN  lint-subscribe-in-loop  <file>:<line>  subscribe( inside a loop with no cap on the number of iterations ...
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: SIL1 -- judging a call outside a loop WARNs a single subscribe(
# Mutation: SIL2 -- ignoring the cap WARNs a loop bounded by a constant or a checked limit
# Mutation: SIL3 -- ignoring the subscribe-bound comment WARNs a loop whose bound is stated
# Mutation: SIL4 -- reading comment or string text flags a quoted subscribe(
# VCS-free by design.
set -u
# -h/--help prints this header (the comment lines above), never a code line.
case "${1:-}" in -h | --help) sed -n '2,/^set -u$/ { /^#/ s/^# \{0,1\}//p }' "${BASH_SOURCE[0]}"; exit 0 ;; esac
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-subscribe-in-loop: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-subscribe-in-loop "$@"
