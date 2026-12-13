#!/usr/bin/env bash
# lint-failed-read-default.sh — WARNs a number-returning read helper that returns 0.0 for a missing, null, fault, down or stale input.
#
# A helper that returns 0.0 when a slot is missing or its status is not valid turns "I do not know" into a value: a failed temperature is below any
# positive low limit, a failed current never trips, a failed schedule output is written to every command linked to it. isValid() is false for disabled,
# fault, down, stale and null, and a comparison with NaN is false both ways. [ev: issue #1260] [ev: code BStatus.java:287-294] [ev: corpus B1107]
# [ev: corpus B1141] [ev: corpus B650] [ev: corpus B655] [ev: corpus B730 §730.3]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a return in a
# comment, a Javadoc or a string never matches. In a method that returns double, float, int, long, Double or Float and reads a status value (getValue,
# getNumeric, getOut, getStatus, getIn, a slot get), a row is a `return 0`, `0.0`, `0.0f`, `0d` or `0L`:
#   - in the then-branch of an `if` whose condition tests `== null`, isFault(), isNull(), isDown(), isStale(), isDisabled() or `!isValid()`;
#   - in the else-branch of an `if` that tests isValid(), isOk() or `!= null` and has no comparison operator (that one is a decision, not a read check);
#   - as the zero arm of a ternary in a `return` that tests one of those.
# One row per return, at its line. A zero returned as the sum of an empty list (no status branch) and `return Double.NaN;` are clean. The callers of the
# helper are not judged. Advice: return NaN or Optional.empty() and decide at the caller (hold the last good value, go to the safe state, or skip the
# step and say why). Escape: a `// failed-read-ok: <reason>` comment line directly above the return waives the row and prints one INFO row with the
# reason (a documented "unset" sentinel is a reason); a marker with no reason, one that trails code and one further up do not. Advisory: WARN, never FAIL.
# Limits (names only, no types resolved): a zero kept in a local first, a zero built by a helper and a ternary outside a return are not seen.
# The validity predicates themselves are lint-status-validity.
#
# Implementation: rule package go/internal/lint/rules/failedreaddefault on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-failed-read-default <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-failed-read-default.sh [--strict] <src-root>
#   Row:  WARN  lint-failed-read-default  <file>:<line>  failed-read-default: return <zero> in a branch for <test>: a control decision never treats a not-ok input as a number ... (types/logic.md § Tridium rt idioms)
#         INFO  lint-failed-read-default  <file>:<line>  failed-read-default waived: <reason>
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: FRD1 -- dropping the null and fault tests leaves `if (s == null || s.getStatus().isFault()) return 0.0;` clean
# Mutation: FRD2 -- reading every zero return, not only those in a failure branch, WARNs the sum of an empty list
# Mutation: FRD3 -- accepting a marker with no reason, or one that is not directly above, silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-failed-read-default: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-failed-read-default "$@"
