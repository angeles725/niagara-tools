#!/usr/bin/env bash
# lint-async-arg-queue.sh — WARNs an ASYNC action that carries its value in the argument on the default engine queue (the first pending call wins).
#
# The engine's action queue keeps the first pending invocation of a (component, action) pair and drops later ones, whatever their
# argument (ActionQueue.java:26-43, :76-87): three calls with 21, 22 and 23 before the next engine pass run once, with 21. The async
# branch posts and returns null (ComponentSlotMap.java:1328-1335) and a failure is only logged (EngineUtil.java:33-41), so an async action
# that receives "the new value" as its argument applies an old value under load, with no error. Post a no-argument action and read the
# current slots inside it, or override post() and queue Invocations (a CoalesceQueue keeps the last). Rule A2 of
# docs/module-best-practices.md § 7. EngineManager is identical in 4.15.6.20 by bytecode (B1468 §1468.6); ActionQueue was not compared there:
# not verified for 4.15. [ev: issue #1251] [ev: corpus B1316 §1316.1] [ev: corpus B1238 §1238.4]
# WARN rows, on the action's name line, for an action declared through the NiagaraAction annotation with Flags.ASYNC and a parameterType
# (a plain class name, or one that is not: a constant, a baja:Type spec), hidden or not, in a class with no post(Action, ...) override. A class
# that overrides post() is not a row: its own queue decides which call wins (whether that queue is bounded is lint-unbounded-queue's matter).
# An action declared without the annotation is not read. Only named flags are read (Flags.ASYNC, a static import), not numeric flag values,
# as the sibling lints read them. WARN only, never FAIL.
#
# Implementation: rule package go/internal/lint/rules/asyncargqueue on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-async-arg-queue <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-async-arg-queue.sh [--strict] <src-root>...
#   Row:  WARN  lint-async-arg-queue  <file>:<line>  ASYNC action "x" carries its value in the argument (T) on the default engine queue: of several pending calls only the first runs ... (types/actions.md § 2)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: AAQ1 -- ignoring the parameterType WARNs a no-argument async action and a hidden timer callback
# Mutation: AAQ2 -- ignoring a post() override WARNs a class that queues its own Invocations
# Mutation: AAQ3 -- reading an action that is not ASYNC WARNs a synchronous action with an argument
# VCS-free by design.
set -u
# -h/--help prints this header (the comment lines above), never a code line.
case "${1:-}" in -h | --help) sed -n '2,/^set -u$/ { /^#/ s/^# \{0,1\}//p }' "${BASH_SOURCE[0]}"; exit 0 ;; esac
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-async-arg-queue: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-async-arg-queue "$@"
