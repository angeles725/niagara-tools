#!/usr/bin/env bash
# lint-servlet-write-guards.sh — flags a servlet write path that checks permissions on the servlet or the
# user instead of the written target, writes with no target check, or verifies no CSRF token.
#
# A write endpoint must check the caller's permission on the TARGET it writes: BIProtected.getPermissions(cx)
# is cx.getUser().getPermissionsFor(this) (BIProtected.java:44,53 javadoc; BComponent.java:896-903), so
# getPermissionsFor(this) or this.getPermissions(cx) in a servlet reads the servlet's own permissions, and
# BUser.getPermissions(cx) is the caller's permission ON THE USER object (BUser.java:810-835).
# The template and its rationale: types/servlet-write.md. [ev: retro 2026-11-10-mcpn4-history-batch-tools Δ6]
# [ev: corpus B612 §612.2] [ev: corpus B813 §813.4] [ev: corpus B763 §763.2-763.3] [ev: corpus B602 §602.3]
#
# Checks (web code only: a file naming BWebServlet, HttpServlet, WebOp or HttpServletRequest; comments and
# string literals are not code, go/internal/javasrc):
#   self-permission       FAIL  getPermissionsFor(this | user | <x>.getUser()), this.getPermissions(cx),
#                               super.getPermissions(cx), an unqualified getPermissions(cx), user.getPermissions(cx) /
#                               getUser().getPermissions(cx), also through a local bound in the method to the user or the
#                               servlet (BUser caller …; caller = op.getUser(); self = this; then caller.getPermissions(cx))
#                               The cast form u.getPermissions((Context) u) and (javax.baja.sys.Context) u counts, on a user looked up
#                               by name (BUser u = userService.getUser(name)); a helper class that names no servlet type is read for
#                               this row alone when a web file of its own directory names its type (UserRights.mayWrite(name)); a
#                               helper in another directory is not seen. [ev: issue #1256]
#   no-target-permission  WARN  a component write with no check of its target that stops the request first.
#                               Writes: set, setBoolean, setDouble, setFloat, setInt, setLong, setRelTime, setString,
#                               add, remove, invoke, rename, setFlags, reorder, also as a method reference (t::remove).
#                               Not a write: set(v), add(v), rename(x) or setFlags(x) with one argument, remove() with
#                               none, a numeric first argument as in JDBC setInt(1, v) or List.set(0, x), ArrayUtil, and
#                               a variable this file declares only as a collection, PreparedStatement, Atomic*,
#                               Calendar or ThreadLocal. An unqualified call writes the servlet: it counts only in a
#                               method that takes the WebOp or HttpServletRequest.
#                               The check: target.getPermissions(cx), user.getPermissionsFor(target),
#                               ordTarget.canWrite(), the template's requireTargetWrite(target, …), or user.check(target,
#                               …), checkWrite, checkInvoke. The user is getUser() asked of a parameter of the method
#                               (op, cx, req) or of the servlet's own request, or a local holding it.
#                               It guards a write only when both name the same object: the same text without casts,
#                               outer parentheses, this., .get(), .getComponent() and .asComponent(), in which every name
#                               keeps one value: a local assigned once, a parameter never assigned, a field the method
#                               does not assign. A cursor or iterator moved with next() counts as assigned. A local
#                               given such an expression with no call in it stands for it (BComponent c = t;). Anything
#                               else names no object, so nothing guards it.
#                               An invoke permission guards only invoke. A read bit, a self-permission line and a Context
#                               that is no user (null, Context.nullContext, new BasicContext(), a local holding one) are
#                               no check. check(t, bit) and has(bit) must show a write or invoke bit, directly or
#                               through a local.
#                               Forms read (anything else keeps the row): the write inside `if (check)` or in the else
#                               of `if (!check)`; the rest of the block after an `if` one of whose branches leaves
#                               (return, throw, break, continue) when the check fails; the rest of the block after a
#                               throwing check, and past its bare block, synchronized, or try whose every catch leaves
#                               (after the finally); check == true and == false; a boolean or BPermissions local holding
#                               the decision. `x == null || !check` may refuse and `x != null && check` may allow;
#                               `admin || check` proves nothing. A canWrite() or canInvoke() asked of an OrdTarget
#                               resolved with no Context (resolve(base), resolve(base, null), get(), get(base)) is no
#                               check either: the target answers true with no user (OrdTarget.java:286-289; issue #1257),
#                               and lint-ord-target-context reports the test. A requireTargetWrite declared in the same
#                               file counts only when it cannot answer yes without the check.
#   no-csrf               WARN  a BWebServlet that writes and calls no verifyCsrfToken( and names no CsrfProtectedFilter
#                               (a token header or a local named csrfToken alone is no check; an X-Requested-With guard
#                               is lint-servlet csrf-xrw-only's row). A servlet that is a thin adapter over its dispatch
#                               class (types/dashboard.md DUX1) takes the check from it: a type the servlet names in code,
#                               declared in the servlet's own directory by a file named after it, that calls verifyCsrfToken(
#                               or names CsrfProtectedFilter in code. One in another directory is not seen.
#   Accepted limits (the lint reads the text of one method, with no data flow and no call graph):
#     - a write check also allows invoke;
#     - a generated setter on a receiver with no declared type (setEnabled(true)) is not seen as a write;
#     - a labelled break that leaves the statement around a check is read as leaving the method;
#     - a requireTargetWrite of another file is trusted by name; writes in a private helper are not followed (#1800);
#     - the same call text is read as the same object (getService() checked, getService() written);
#     - less common forms give a row: != true, a stream filter, checking all in one loop and writing in another.
#   An X-Requested-With guard in a separate dispatch class (types/dashboard.md DUX1) is not seen, and the no-csrf row
#   is still true there, since X-Requested-With is no session-bound token (B813 §813.4).
#
# Implementation: go/internal/lint/rules/servletwriteguard on the Go lint engine (go/README.md); this wrapper execs
# `n4lint lint-servlet-write-guards <args>`, built on demand by go/go-tool.sh (needs `go` on PATH, exit 3 otherwise).
#
# Usage:  lint-servlet-write-guards.sh [--strict] <src-root>
#   Row:  FAIL|WARN  <check>  <file>:<line>  <detail>
#   Exit: 0  no FAIL and no WARN (or WARN without --strict) · 1  any FAIL, or any WARN under --strict · 3  usage/env or an unscannable source file
# Empty root: a root with no *.java under it is an env error (exit 3), never a clean pass.
# VCS-free by design (kit-links L2).
# Mutation: SWG1 -- a types/servlet-write.md template whose requireTargetWrite call reads getPermissionsFor(this) fails SWG1
# Mutation: SWG3 -- dropping `this` from the self-permission pattern passes getPermissionsFor(this) (SWG3 red)
# The rule's own mutation pins (user receiver, aliases, guard order, receiver match, the template helper, X-Requested-With,
# the csrf call, web scope) live in
# the Go source with its golden cases (go/internal/lint/rules/servletwriteguard).
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-servlet-write-guards: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-servlet-write-guards "$@"
