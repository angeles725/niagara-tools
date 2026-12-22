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
#                               add, remove, invoke, also as a method reference (t::remove). Not a write: set(v) or
#                               add(v) with one argument, remove() with none, a numeric first argument as in JDBC
#                               setInt(1, v) or List.set(0, x), ArrayUtil, and a variable this file declares only as
#                               a collection, PreparedStatement, Atomic*, Calendar or ThreadLocal. An unqualified
#                               call writes the servlet: it counts only in a method that takes the WebOp or
#                               HttpServletRequest.
#                               The check: target.getPermissions(cx), getPermissionsFor(target),
#                               ordTarget.canWrite(), the template's requireTargetWrite(target, …), or on the user
#                               (….getUser() or a local holding it) check(target, …), checkWrite, checkInvoke.
#                               It guards a write only when both name the same object: the same text without
#                               casts, outer parentheses, this., .get(), .getComponent() and .asComponent(). A local
#                               declared once from such a form stands for it. getService() checked does not guard
#                               target.set, nor pair.source pair.dest, nor folder folder.get(n). No object, no check:
#                               a bare set(…) or this.set(…) is never guarded.
#                               An invoke permission guards only invoke. A read bit, a null Context (also
#                               (Context) null, Context.nullContext) or a self-permission line is no check.
#                               Forms read (anything else keeps the row): the write inside `if (check)` or in the
#                               else of `if (!check)`; the rest of the block after an `if` whose branch leaves
#                               (return, throw, break, continue) when the check fails; the rest of the block after a
#                               throwing check, and past its try when every catch leaves (after the finally);
#                               check == true and == false; a boolean or BPermissions local declared with the
#                               decision and never assigned again. `x == null || !check` may refuse and
#                               `x != null && check` may allow; `admin || check` proves nothing. A canWrite() or
#                               canInvoke() asked of an OrdTarget resolved with no Context (resolve(base),
#                               resolve(base, null), get(), get(base)) is no check either: the target answers true
#                               with no user (OrdTarget.java:286-289; issue #1257), and lint-ord-target-context
#                               reports the test. A requireTargetWrite declared in the same file counts only when it
#                               cannot answer yes without the check; one declared elsewhere is trusted by name (the
#                               lint reads one file).
#                               Limits (no data flow): a `break label` that leaves only a labelled statement around
#                               the check is read as leaving; a name reassigned after its check keeps the check;
#                               the same text is taken as the same object, also for a call such as it.next().
#   no-csrf               WARN  a BWebServlet that writes and calls no verifyCsrfToken( and names no CsrfProtectedFilter
#                               (a token header or a local named csrfToken alone is no check; an X-Requested-With guard
#                               is lint-servlet csrf-xrw-only's row). A servlet that is a thin adapter over its dispatch
#                               class (types/dashboard.md DUX1) takes the check from it: a type the servlet names in code,
#                               declared in the servlet's own directory by a file named after it, that calls verifyCsrfToken(
#                               or names CsrfProtectedFilter in code. One in another directory is not seen.
#   Scope limits: there is no data flow and no call graph. A receiver is matched by variable name (reassigning it
#   after the check is not seen). A check in another method than the write gives a row (wrap it as requireTargetWrite
#   and call it in the writing method), and a write in a private helper is not attributed to its caller. Rows also
#   come from forms not read: the rest of the block after an `if` whose else leaves, a loop, switch, try or
#   if without braces as the branch, and the global user map `getUser().getPermissions().has(OPERATOR_WRITE)`,
#   which is no target check. An X-Requested-With guard in a separate dispatch class (types/dashboard.md DUX1) is
#   not seen, and the no-csrf row is still true there, since X-Requested-With is no session-bound token
#   (B813 §813.4).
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
