#!/usr/bin/env bash
# lint-context-unused.sh — WARNs a handler, RPC method or job run(Context) that writes another component and never uses its Context.
#
# A set is checked for permission and audited only when its Context is not null and has a user (baja
# com/tridium/sys/schema/ComplexSlotMap.java:662), and a generated one-argument setter passes null: a method that is
# handed the caller's Context and writes with `other.setFoo(v)` makes a null-Context write, with no permission check on
# that slot and no audit record. A job is submitted with the caller's Context and BSimpleJob hands the same one to
# run(cx), so what the job changes is audited only where its code passes cx on (BJobService.java:164-184, BJob.java:431-446,
# BSimpleJob.java:48-52, :87-105). lint-null-context-write sees a literal null only; lint-niagara-rpc says a generated
# setter "is not seen". Doctrine: types/security.md § 1.1. [ev: issue #1240] [ev: corpus B1477 §1477.4]
# [ev: code baja com/tridium/sys/schema/ComplexSlotMap.java:662] [ev: code BSimpleJob.java:87-105] [ev: code box-rt javax/baja/box/BIServerSideCallHandler.java]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/, a part's own test/ and build/ and every -wb part (Workbench client code: its
# setters write widgets, and the session carries the user) not entered. Java is read as code.
# A method is judged when it has a parameter of type Context and is one of: do<Name>(..., Context); a method annotated
# @NiagaraRpc; a non-private, non-static method of a class that implements BIServerSideCallHandler (handlers have the
# shape `BValue name(BComponent comp, BValue value, Context cx)`, docDeveloper BTestServerSideCallHandler.java:33);
# run(Context) of a class that extends BSimpleJob (or a same-file subclass). It is a row when its body (a) calls a
# one-argument `.setXxx(v)` or a two-argument `.set(prop, v)` on a receiver other than this/super, and (b) never names
# its Context parameter. One method is one row, at the method name, naming the first write. Not counted: writes on this,
# `set(prop, v, cx)` and `setFoo(v, cx)`, a few JDK and servlet setters (setHeader, setStatus, setName, ...) and a
# number as the first argument of set (list.set(0, x)); a list.set(i, x) with a variable index can still row.
# A method with no such write of its own is followed one level into the PRIVATE methods of its class that it calls
# (issue #1800): a write there is a row of the method, naming both. A helper that is judged itself and takes a Context
# has its own row. A helper's write on an object it has just created with new is not counted.
# Limits: one call deep, no data flow (naming cx anywhere in the method, even only to log it, clears the row, and a
# helper that is handed cx is not read); the argument count is the top-level commas of the call. ASYNC actions and
# post() are not judged. A `// context-ok: <reason>` comment line directly above the method (annotation lines between
# are skipped) turns the row into an ADVISORY row that prints the reason; a marker with no reason waives nothing.
#
# Implementation: rule package go/internal/lint/rules/contextunused on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-context-unused <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-context-unused.sh [--strict] <src-root>
#   Row:  WARN      lint-context-unused  <file>:<line>  <Class>.<method>(Context <cx>) writes another component with <setFoo(v)|set(prop, v)> (line <n>) and never uses <cx>: the write has no Context ... (types/security.md § 1.1)
#         ADVISORY  lint-context-unused  <file>:<line>  waived (<reason>): <Class>.<method>(Context <cx>) writes another component with ... (types/security.md § 1.1)
#   Exit: 0  clean or WARN-only (an ADVISORY row never counts) · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: CU1 -- dropping the RPC annotation or the handler-class case leaves rpcWrite() and hello() clean
# Mutation: CU2 -- counting this.setLabel(...) or setCount(...) as a write to another component WARNs doSelf()
# Mutation: CU3 -- dropping the BSimpleJob test WARNs NotJob.run
# Mutation: CU4 -- accepting a marker with no reason waives doBare(); counting the ADVISORY row toward --strict fails the run
# Mutation: CU5 -- dropping the srcTest/test/build prune WARNs the handlers in test source
# Mutation: CU6 -- dropping the -wb skip WARNs doLoadValue(Context cx) of a Workbench manager that sets a table
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-context-unused: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-context-unused "$@"
