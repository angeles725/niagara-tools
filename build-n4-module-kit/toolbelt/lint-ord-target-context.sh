#!/usr/bin/env bash
# lint-ord-target-context.sh — WARNs a permission test on an ORD target that was resolved without the caller's Context, and a Context's user read with no null test.
#
# `ord.resolve(base, null).canWrite()` is a gate that never closes: OrdTarget.canWrite() is `securityTarget != null ? securityTarget.canWrite(this) : true`,
# and the permissions of the target come from the Context the ORD was resolved with, so with no user the target answers true (OrdTarget.java:268,
# :286-289). BComponent.getPermissions(cx) returns BPermissions.all for a null Context or one with no user (BComponent.java:1976-1980). A call made
# by a link or a timer reaches changed() and the handlers with a null Context (block 1470 §1470.4; block 1316 §1316.2). The kit says so
# (types/security.md § 4.4), and lint-servlet-write-guards used to accept `ordTarget.canWrite()` as a target check with no look at how the target was
# resolved. [ev: issue #1257] [ev: code OrdTarget.java:268,286-289] [ev: code BComponent.java:1976-1980] [ev: corpus B1316 §1316.2]
# [ev: doc module-best-practices §7 rule A10] [ev: doc security.txt:159-173]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a call in a
# comment, a Javadoc or a string never matches. Row 1: canRead(), canWrite() or canInvoke() asked of an OrdTarget resolved with no Context: a variable
# assigned in the same method from a call of resolve or get with no argument, one argument (the base) or two with a null last, or such a call chain
# itself ("the target answers true with no user; resolve with the WebOp or the action's cx"); one row per line, at the test. Row 2: a call on
# cx.getUser() (a receiver named cx, ctx or context) or on a bare getUser() in a do<Action> or changed body with no null test of that Context or of
# getUser() before it in the method (== or != null, nonNull, isNull, requireNonNull). In lint-servlet-write-guards a target test that row 1 names no
# longer counts as the target check for `no-target-permission`.
# Row 3 (issue #1561): the same read in the handler of an ASYNC action of a class with no post(Action...) override that queues
# `new Invocation(this, action, arg, cx)`: the default post() drops the Context and the engine runs the queued action with a null
# one (EngineManager.java:310), so it is a null read, and the row says so instead of row 2's message (one row per line).
# Escape: a `// ord-context-ok: <reason>` comment line directly above the line turns the row into an ADVISORY row that prints the reason (it never counts
# under --strict); a marker with no reason, one further up, one that trails code and a block comment do not.
# Limits: one method body; a helper that receives the target, a Context from another file and a custom BOrdScheme (types/security.md § 4.4) are not
# read; a write with a null Context is lint-null-context-write's matter.
#
# Implementation: rule package go/internal/lint/rules/ordtargetcontext on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-ord-target-context <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-ord-target-context.sh [--strict] <src-root>
#   Row:  WARN  lint-ord-target-context  <file>:<line>  <OrdTarget t> resolved with no Context (<call>) is asked canWrite(): the target answers true with no user; ... (types/security.md § 4.4)
#   Row:  WARN  lint-ord-target-context  <file>:<line>  <Class>.<method>() reads cx.getUser() with no null test of the Context or of getUser() before it: ... (types/security.md § 4.4)
#   Row:  WARN  lint-ord-target-context  <file>:<line>  <Class>.<method>() reads cx.getUser() in the handler of ASYNC action "x", whose class has no post() override that queues new Invocation(this, action, arg, cx): a queued run has a null Context ...
#   Row:  ADVISORY  lint-ord-target-context  <file>:<line>  waived (<reason>): <the row above>
#   Exit: 0  clean, WARN-only or ADVISORY-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: OTC1 -- reading a resolve with a Context argument (the WebOp or cx) WARNs the check that does close
# Mutation: OTC2 -- reading only a variable assignment misses the call chain that is asked directly
# Mutation: OTC3 -- dropping the null-test search WARNs a getUser() read behind cx != null
# Mutation: OTC4 -- accepting a marker with no reason, or one that is not directly above, turns the row into an ADVISORY row
# Mutation: OTC5 -- counting an ADVISORY row toward --strict fails a waived run
# Mutation: OTC6 -- judging a non-ASYNC handler, or a class whose post() queues the Context, with the ASYNC row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-ord-target-context: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-ord-target-context "$@"
