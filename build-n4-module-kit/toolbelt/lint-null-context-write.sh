#!/usr/bin/env bash
# lint-null-context-write.sh — flags component writes/invokes made with a null Context.
#
# A write with a null Context — `parent.set(prop, val, null)` or `comp.invoke(act, arg, null)` —
# is a DOUBLE hazard: (1) it skips the AuditHistory record (no who-changed-what), and (2) it
# grants BPermissions.all, bypassing RBAC. A servlet/dashboard write must carry the invoking
# user's Context: `new BasicContext(BUser.getUserFromSubject(...))`. See types/security.md §1.
# Advisory (WARN): some framework-internal writes legitimately pass null. [ev: retro 2026-09-19-security-model]
# A write is judged on its whole statement: the argument list of `.set(` `.setInt(` `.setBoolean(` `.setDouble(`
# `.invoke(` is read to its balanced `)` across lines, and the row WARNs when it has two or more arguments and
# the last one is `null` or a null cast to Context (`(Context) null`, `(javax.baja.sys.Context)null`). The row
# line is the line of the call (where `.set(` is), and one line gives one row however many writes it holds.
# Station-internal seed (issue #459): a null-Context write is no row when the code provably seeds a component
# it owns with no caller-supplied value: the file serves no request (no BWebServlet, HttpServletRequest/
# Response, WebOp, @NiagaraRpc or doGet/doPost/service), the write is in a method or constructor, its receiver
# is `this` or a local name every assignment of which in the method is `(Cast) get(...)`/`this.get(...)` (an own
# child), `new X(...)` or `X.TYPE.getInstance()`, never a parameter, and no value argument names a parameter.
# Doctrine reading: types/security.md §1.1 is the servlet/user-write hazard (audit attribution + RBAC of the
# invoking user); a station-internal write has no user to attribute, and a null Context is the documented norm
# there (types/actions.md `fire(..., null)` for autonomous events, Slot-o-Matic setters `set(x, v, null)`). It
# cannot prove a receiver that is a parameter, a field, a field access or a call result, or a value that flows
# from a caller: those stay rows (my-module writeBool(comp, slot, v) does).
#
# No-Context rows (issue #1263): a write that carries no Context at all is the same hazard as a null one: `set` checks the
# user's permission and writes the audit row only when the Context is not null and has a user (ComplexSlotMap.java:662-666,
# :814), `invoke` likewise (ComponentSlotMap.java:1319-1325, :1366), `add(name, BLink)` on a running component checks the user
# only for a non-null Context (ComponentSlotMap.java:1683-1686), and a `set` made on a thread of the module runs the target's
# changed() and its links on that thread with the Context passed (:705-712). [ev: corpus B1316 §1316.2, B1470 §1470.4]
# [ev: doc module-best-practices §7 rule T9] Row, `no-Context write in <place>: <source>`: on a component other than `this`
# (a receiver that is `this`, absent, a call result, a static class or a name declared with a collection, servlet or atomic type
# is not read), (1) `add(` with two or three arguments or `remove(` with one, (2) a generated one-argument setter `setX(v)`, in
# a do<Action> with no Context parameter, a request handler (a WebOp or HttpServletRequest/Response parameter, doGet, doPost,
# doPut, doDelete, service) or a thread body; and (3) in a thread body only, `set`, `setInt`, `setBoolean`, `setDouble`,
# `setFloat`, `setLong`, `setString`, `setEnum` and `invoke` with no Context argument. A thread body is a `run()` with no
# parameters, or the arguments of `new Thread(`, `.execute(`, `.submit(`, `.schedule*(`, `.invokeLater(`, `.runAsync(`,
# `.supplyAsync(` and of `.post(`/`.enqueue(` on a name holding "worker". A call with a Context argument (cx, ctx, context, op, a
# name ending in Context) is clean, so a Context captured from the caller and passed on is no row. The station-internal seed
# exemption above applies: `this`, an own child, no value from a parameter, a file that serves no request. A line with a
# null-Context row has no second row. Escape (these rows only): a `// null-context-ok: <reason>` comment line directly above the
# line of the call; a marker with no reason, one further up and one that trails code do not silence it. Limits: names only; a
# task built apart from the call that hands it to an executor, a lambda stored in a field and a helper another class calls are not
# followed. `--strict` (a leading flag, issue #1263) turns any WARN row into exit 1.
#
# A bql: ORD resolved with no caller Context — `BOrd.make("…bql:…").get(base)`, `.resolve(base)`, a bare
# `.get()`/`.resolve()` or a `null` Context — runs the query with no user, so it sees every component regardless
# of permissions (BOrd.java:90-107 pass null; corpus B1237 §1237.7 rule 4). The window starts at the string
# literal holding `bql:` and ends at the first `;` or `{`; only the get/resolve called right on that ORD
# (`"…bql:…" [+ …]) .get(…)`) is judged, so another one-argument call in the statement is not. A query string
# held in a variable is not followed (owed Go lint G4). -wb parts are skipped by this rule only (client code,
# the session carries the user); the null-Context write rule scans every part.
# See types/logic-authoring.md § BQL from code. [ev: retro n4-course-drivers-bql-ords-files Δ1]
# Java is read through the shared scanner (go/internal/javasrc Strip: comments out, a // or /* inside a literal
# is code), then literal contents are blanked for matching; the bql literal is found before blanking. A null
# Context is judged inside the get/resolve call's own parentheses only: `foo(ord.get(base, cx), null)` is clean
# (issue #293).
#
# Implementation: rule package go/internal/lint/rules/nullcontext on the shared engine go/internal/lint
# (walker, parser, row formatter; go/README.md). This wrapper is the stable entry point: go/go-tool.sh
# `go_tool_bin` builds go/bin/n4lint when it is missing or older than a Go source, then this script execs
# `n4lint lint-null-context-write <args>`. Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-null-context-write.sh [--strict] <src-root>
#   Row:  WARN  lint-null-context-write  <file>:<line>  null-Context write: <source>
#   Row:  WARN  lint-null-context-write  <file>:<line>  no-Context write in <place>: <source>
#   Row:  WARN  lint-null-context-write  <file>:<line>  bql: ORD resolved without the caller's Context (pass get(base, cx)): <source>
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, an unscannable source file or a sub-directory find cannot enter
# Empty root: a root with no *.java under it is an env error (exit 3), never a clean pass; stdout gets
# `ERROR  lint-null-context-write  <root>  no *.java sources found (wrong path or empty source tree)` (go/internal/lint
# Spec.EmptyError; declared difference 2026-10-23: the bash lint exited 0 with no row).
# Declared differences from the bash lint (truth fix 2026-10-23, R8-D14): the bash regex matched one line
# (`\.(set|...|invoke)\(.*,\s*null\s*\)`), so it missed a multi-line write and `(Context) null`, and it
# flagged a null that belonged to a nested call (`c.set(p, foo(x, null))`) or to another call on the line
# (`a.set(p, v); b.foo(x, null);`). Both now follow the write's own argument list.
# VCS-free by design.
# Mutation: NCW2 -- drop the ,null match and NCW2 stops warning on set(...,null)
# Mutation: NCW-finderr -- ignoring the walk error (internal/lint Walk) skips an unreadable sub-directory and reports clean
# Mutation: NCW-bql1 -- dropping the one-argument get/resolve match passes get(Sys.getStation()) clean
# Mutation: NCW-bql2 -- checking only the bql: line misses .get(base, null) on a later line
# Mutation: NCW-literal -- matching the unblanked Strip text WARNs on a write quoted inside a string literal
# Mutation: NCW-wb-write -- skipping -wb files for both rules drops the -wb null-Context write row
# Mutation: NCW-stmt -- matching the write on one line misses c.set(p,\n v,\n null) and (Context) null
# Mutation: NCW-seed -- dropping the station-internal seed check WARNs an rt own-child seed from constants again
# Mutation: NCW-nc1 -- dropping the Context-parameter test WARNs a do<Action> that has a Context
# Mutation: NCW-nc2 -- reading every receiver WARNs a collection, a servlet response and an atomic
# Mutation: NCW-nc3 -- reading every lambda WARNs a forEach; only a task handed to a thread or an executor is a thread body
# Mutation: NCW-nc4 -- dropping the this and own-child exemption WARNs a component that seeds itself
# Mutation: NCW-bql-unrelated -- matching a one-argument get( anywhere in the window flags params.get("x") beside a clean get(base, cx)
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-null-context-write: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-null-context-write "$@"
