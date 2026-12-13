#!/usr/bin/env bash
# lint-tags-hot-path.sh — WARNs a tag read inside changed(), a timer callback or a loop body.
#
# A tag test is a slot lookup and then the implied path; each call builds a new SmartTagSet, ImpliedTags and ComponentTags and re-reads the service
# status, and a miss runs ComponentRelations.getAll over every property and every inbound relation. In a hot callback that cost is paid on every event.
# No timing was taken (gap B1488-G1), so the row is advisory. [ev: issue #1325] [ev: corpus B1488 §1488.2] [ev: corpus B1488 §1488.3]
# [ev: code BComponent.java:101-153] [ev: code GetTagExpression.java:63-71] [ev: code ComponentRelations.java:121-168] [ev: corpus B1488 §1488.8]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a call in a
# comment, a Javadoc or a string never matches. A row is a `.tags().get(`, `.tags().contains(` or `.relations()` call (a receiver is required) inside:
#   - changed, added or removed with a Property parameter; the do<Name> handler of an action a Clock.schedule* call names; a poll or ping callback (doPing,
#     ping, pingOk, pingFail, poll, pollOk, pollFail, readOk, readFail); or a same-class method one of them calls, to any depth (the callback walk of
#     lint-job-submit-in-callback);
#   - the body of a for, while, do or forEach( loop in any method but a lifecycle one (started, stopped, atSteadyState, serviceStarted, loaded): a pass at
#     start is the advice, and a tag read in started() is clean.
# One row per call, at its line. Advice: read a slot instead, or cache the answer at start. Escape: a `// tags-hot-path-ok: <reason>` comment line directly
# above the line; a marker with no reason, one that trails code and one further up do not. Advisory: WARN, never FAIL.
# Limits (names only, no types resolved): a tags() of another class is read as the tag API; a read through a helper of another class is not seen.
# The rules a dictionary ships are lint-tag-rule-condition.
#
# Implementation: rule package go/internal/lint/rules/tagshotpath on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-tags-hot-path <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-tags-hot-path.sh [--strict] <src-root>
#   Row:  WARN  lint-tags-hot-path  <file>:<line>  tags-hot-path: <call> in <where>: each call builds a new SmartTagSet, ImpliedTags and ComponentTags ... (types/logic.md § Ship a tag dictionary)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: THP1 -- dropping the callback walk leaves a read in changed() and in a helper it calls clean
# Mutation: THP2 -- dropping the loop pass leaves a read in a loop body clean; reading started() loops WARNs the advice itself
# Mutation: THP3 -- reading any tags( or relations( call, not the .tags().get/.contains and .relations() forms, WARNs the other calls
# Mutation: THP4 -- accepting a marker with no reason, or one that is not directly above, silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-tags-hot-path: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-tags-hot-path "$@"
