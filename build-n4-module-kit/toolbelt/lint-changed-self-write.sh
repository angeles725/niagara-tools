#!/usr/bin/env bash
# lint-changed-self-write.sh — WARNs a changed() branch that writes back the property it tests, with no comparison against the current value (a stack overflow).
#
# changed() runs on the same stack as the set that caused it, so a branch for property `p` that sets `p` (or a property whose own
# branch sets `p` back) calls changed() again, and again, until the stack overflows. A set of a value equal to the stored one returns
# before any callback, so a write-back of an equal value ends the loop and a write-back of a different one continues it. A
# StackOverflowError is an Error: a catch (Exception) around the callback does not stop it, and it reaches the code that made the
# first set. Async actions exist to break feedback loops. [ev: issue #1269] [ev: code ComplexSlotMap.java:637]
# [ev: code ComponentSlotMap.java:705-712] [ev: code ComponentSlotMap.java:733-741] [ev: doc devguide execution.txt:42]
# [ev: corpus B1114] [ev: doc module-best-practices §7 rule T3] The `catch (Exception)` that lets an Error pass is [INFER].
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as
# code: a call in a comment, a Javadoc or a string never matches. In each `changed(Property p, ...)` the branches `if (<cond>)` whose
# condition tests a property X (`p == X`, `X == p`, `p.equals(X)`, `X.equals(p)`) are read. A write is a call, with no receiver or on
# this, of the generated setter `setX(...)` or of set, setDouble, setInt, ... whose first argument is the property; a bare-name call of
# a method of the same class is followed one level (the row names the helper). A write is guarded when an `if` before it in the branch
# (in the helper body, before it there) has a condition that names get<X> or get(X) and compares (==, !=, <, >, equals, abs, compareTo):
# a deadband counts. Row: an unguarded write of X in the branch for X, or an unguarded write of Y in the branch for X when the branch
# for Y writes X unguarded too (two branches that write each other), one per call, at its line.
# Escape: a `// self-write-ok: <reason>` comment line directly above the line of the call; a marker with no reason, one further up, one
# that trails code and a block comment do not silence it. Advisory: WARN, never FAIL.
# Limits: names only, no types are resolved; a helper of another class, two components that write each other (found only by running)
# and a guard that does not name the written property are not read. The hot-write shape stays with lint-changed-hot-write.
#
# Implementation: rule package go/internal/lint/rules/changedselfwrite on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-changed-self-write <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-changed-self-write.sh [--strict] <src-root>
#   Row:  WARN  lint-changed-self-write  <file>:<line>  <Class>.changed() branch for <X> writes <Y> through <call> with no comparison against get<Y>() before it: ... (types/logic.md § changed() self-write)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: CSW1 -- dropping the guard test WARNs a clamp that compares with the current value first
# Mutation: CSW2 -- reading every set<Name>( call WARNs a write of another property or on another receiver
# Mutation: CSW3 -- dropping the one-level helper walk leaves a write in a helper that a branch calls clean
# Mutation: CSW4 -- accepting a marker with no reason, or one that is not directly above, silences the write
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-changed-self-write: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-changed-self-write "$@"
