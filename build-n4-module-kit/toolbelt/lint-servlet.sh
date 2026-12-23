#!/usr/bin/env bash
# lint-servlet.sh — BWebServlet security lint for Niagara N4 Java modules (Campaign 8 PR12, B813).
#
# Scans *.java files under <src-dir> that extend BWebServlet or declare doGet/doPost/service
# handlers. The class header is read as one text with comments blanked, so `extends` and BWebServlet may
# sit on one line, on separate lines or apart by a comment (`class B extends` / `    BWebServlet {`); a servlet
# with nothing to report prints no row (the report-module member tells that PASS "clean" from SKIP "no
# BWebServlet" by reading the same header, go/internal/reportmodule declaresServlet) [ev: retro wymx-planta3-module Δ3]. Dot-directories and *-worktrees sub-directories are pruned (D9b). Reports per-check rows.
#
# auth, unbounded-set and log-in-handler also read the PRIVATE methods of the class that a handler calls, one level
# (issue #1800), when the handler's own body has no row of that check: the row stays on the handler and names both.
# For auth, a permission call in the handler (or in an earlier helper) before the call protects the helper.
#
# Checks:
#   auth          FAIL  a doGet/doPost/service handler body has a component write with no permission decision that
#                       stops the request first: of the written target, or of the user's global permissions
#                       (getUser().getPermissions().has…, checkCanWrite). `getUser() == null` or a logged user is
#                       no decision. The write calls and the forms read are those of lint-servlet-write-guards.sh,
#                       no-target-permission (issue #1798).
#   input-400     FAIL  Double.parseDouble( or Integer.parseInt( that no try statement encloses (its block or a
#                       try-with-resources specification, go/internal/javasrc TryBlocks) whose try keyword is in
#                       the same method or class-level lambda body (javasrc Scopes) (fixed 2026-10-24: the 5-line
#                       look-back took a try of another handler, or one already closed, as the guard, and the
#                       `try {` regex missed try-with-resources).
#   unbounded-set WARN  .setDouble/.setFloat/.setInt/.setLong/.setRelTime( in a handler body with no
#                       getMin()/getMax()/getFacets()/MIN/MAX/clamp in the same body.
#   catch-no-400  WARN  the catch that answers a Double.parseDouble(/Integer.parseInt(/Long.parseLong(/
#                       Double.valueOf( call has no 400 response in its own body (400, SC_BAD_REQUEST,
#                       sendError(, setStatus(, jsonError( or sendJson(); the row is at the catch line. That
#                       catch is read structurally (go/internal/javasrc TryBlocks: try-with-resources, catch
#                       clauses attached to the try block's closing brace): the first clause catching
#                       NumberFormatException or a supertype on the innermost enclosing try, outward past a
#                       try without one and past a clause that throws; when none catches it, the first clause
#                       of the innermost try that has one (fixed 2026-10-24: the bash/awk took the first catch
#                       within 4 lines after the try's end, unrelated or of an outer try, and missed
#                       try-with-resources and the right multi-catch clause). A catch whose only statement
#                       is `return <expr>;` (no ?:) where expr passes to a call a name the try's parse call
#                       received (`catch (NumberFormatException e) { return range.get(tag); }`) re-reads the
#                       input a second way and is no row: it proves the fallback is a function of the input,
#                       not that the second read rejects a bad value (BEnumRange.get(String) throws on an
#                       unknown tag; a lookup mapping any text to a value would pass too) [ev: issue #459].
#   cache-nofinger WARN Cache-Control max-age>0 in the file without a fingerprinted resource
#                       (static detection: Cache-Control and max-age=[1-9] on one line). No row when every
#                       max-age literal on the line is the then-branch of a ternary whose condition is a
#                       fingerprint test, getParameter("v"|"ver"|"version") != null with no || and no ?:
#                       (`req.getParameter("v") != null ? "public, max-age=3600" : "no-cache"`), or a
#                       boolean parameter of the private method holding the line that every call of that
#                       name in the file passes such a test [ev: issue #459]. A build-time token
#                       replacement in a gradle script is not read: the servlet alone does not prove the
#                       request carries the token, so an unconditional max-age stays a row.
#                       It also reads the rc/ pages (issue #1035): the nearest rc/ or src/rc/ at or above the servlet's
#                       directory (at most 10 levels; never past the servlet's own module: a directory holding a gradle
#                       script, build.gradle(.kts) or settings.gradle(.kts), a module-include.xml or a <part>.gradle(.kts),
#                       or named *-rt / *-ux is looked at for its own rc/ and ends the climb, so another module's rc/
#                       is never read; rc/vendor and rc/ext are not read) is
#                       scanned as rc-scan static-url-nover reads it (go/internal/rcscan Unfingerprinted), keeping the
#                       references to the servlet's own static paths: a relative img/, css/ or js/ path, or one of
#                       them under /<getServletName()>/, with no ?v= (/module/ and /file/ are the station's
#                       FileServlet, not the servlet). An unfingerprinted max-age row then names the first such
#                       reference (`; rc/index.html:3 references js/app.js without ?v= (and N more)`); a max-age gated
#                       on a ?v= request passed before and now WARNs when such a reference exists, since the requests
#                       the page sends never take the cached branch. A servlet is tied to the page by module, not by
#                       route: a servlet that serves only an API still sees the module's rc/ references. The rc-scan
#                       waiver (`rc-scan: allow static-url-nover <reason>`) excuses a reference here too. An rc/ file
#                       it cannot read is an env error for the servlet file, as an unreadable source file is: stderr
#                       `cannot scan <file>: lint-servlet: rc/ pages could not be read: <why>`, exit 3, the file's
#                       rows still printed (without the evidence).
#   log-in-handler WARN LOG.info( inside a doGet/doPost/service handler body.
#   csrf-xrw-only WARN  X-Requested-With check in the file with no CsrfUtil/x-niagara-csrfToken/
#                       csrfToken reference — XHR-only guard is weaker than Niagara CSRF token.
#                       The row anchors at the first code line naming the header.
#                       [ev: corpus B813]
#   api-response-headers INFO  a doGet/doPost/service handler that calls getWriter()/getOutputStream()
#                       but the class has no setHeader("X-Content-Type-Options",...) and no
#                       setApiHeaders()/applyHeaders() helper call anywhere. Information only: the
#                       station's header providers reach every module servlet through
#                       TridiumSecurityFilter, and a servlet-level header REPLACES them.
#                       [ev: corpus B1133 UXS1] [ev: corpus B1349 C1]
#   identity-from-request WARN  getRemoteUser() used as a value (assigned, passed on, logged, returned) in a method that has a
#                       WebOp in scope (a parameter or a name in its body): use op.getUser().getUsername(); the WebOp is the
#                       request's Context and carries the BUser, the container name is SlotPath-escaped (not confirmed on a
#                       station) and needs a second lookup. A null test (== null, != null, either side), a call whose result is
#                       dropped and a method with no WebOp (a plain servlet filter) are clean. types/servlet-write.md. [ev: issue #1264]
#   handler-size  WARN/FAIL  a method of a servlet file spanning more than 80 lines (its name line to its closing
#                       brace, go/internal/javasrc Decls): the servlet is a router and each route group's
#                       handling belongs in its own ux/route/<Route>Handler class (types/dashboard.md DUX1).
#                       WARN with no MODULE-MAP.md or a `modularity: legacy` map (FAIL under --strict); FAIL in
#                       a `modularity: strict` module (go/internal/lint ModuleMode). [ev: retro modularity-gaps Δ6]
#
# Every check reads code, never a // or /* */ comment (a Javadoc included). Code shapes (handler and
# class declarations, calls, braces, try/catch, the 400 indicators) also ignore string and char literal
# contents, so "}" or "Integer.parseInt(" in a string is no code; the header names (X-Requested-With,
# X-Content-Type-Options, the CSRF token) and the Cache-Control value are read with literal text kept.
#
# WARN -> FAIL under --strict; INFO rows never escalate. Deferred: R12.2 step-up re-auth (B803 — no static primitive).
#
# Implementation: rule package go/internal/lint/rules/servlet on the shared engine go/internal/lint
# (walker, parser, row formatter; go/README.md). This wrapper is the stable entry point: go/go-tool.sh
# `go_tool_bin` builds go/bin/n4lint when it is missing or older than a Go source, then this script execs
# `n4lint lint-servlet <args>`. Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-servlet.sh <src-dir> [--strict]
#
#   Row format:  FAIL|WARN|INFO  <check>  <file>:<line>  <detail>     (<file> relative to <src-dir>)
#   Exits:       0  no FAIL (WARN-only is still 0) · 1  any FAIL · 3  usage/env (K20), incl. a
#                sub-directory the walk could not enter (no row is printed) or an unreadable source
#                file (the other files are still scanned)
#   Empty root:  a <src-dir> with no *.java under it is an env error (exit 3), never a clean pass; stdout
#                gets `ERROR  lint-servlet  <src-dir>  no files to scan (K20: wrong path or empty
#                scaffold)`, the lib/scan-files.sh K20 row (go/internal/lint Spec.EmptyError keeps it).
#
# This script is VCS-free by design; version control is never invoked.
# kit-links.bats L2 enforces the no-version-control rule on all toolbelt scripts.
# [ev: retro campaign8-lint-servlet] [ev: retro go-lint-servlet]
# Mutation: LSV1 -- removes auth gate check, allowing a doPost with write but no getRemoteUser() to pass
# Mutation: LSV4b -- reading the X-Requested-With flag from raw lines reports a guard documented only in a Javadoc
# Mutation: LSV2c -- matching the parse calls on raw lines FAILs input-400 on a commented-out Double.parseDouble(
# Mutation: LSV2d -- starting the catch search after the try's closing line passes "} catch (E e) { v = 0; }"
# Mutation: LSV2e -- a 5-line look-back for "try {" lets doGet's try guard doPost's Integer.parseInt(
# Mutation: LSV2f -- taking the first catch within 4 lines of the try's end judges a multi-catch by its IOException clause
# Mutation: LSV2g -- finding the try by the "try {" regex FAILs a parse inside try (Reader r = open()) { ... }
# Mutation: LSV2h -- dropping the re-read check WARNs `catch (NumberFormatException e) { return range.get(tag); }`
# Mutation: LSV8 -- not reading rc/ drops the evidence on the unfingerprinted max-age and the whole row of the gated one
# Mutation: LSV11 -- climbing past a build.gradle / module-include.xml names another module's rc/ reference
# Mutation: LSV12 -- dropping the rc/ read error passes clean with no evidence and exit 0
# Mutation: LSV9 -- WARNing the gated max-age without looking at the references fires on a fully fingerprinted rc/
# Mutation: LSV7 -- removes api-response-headers check, so a doGet with getWriter() but no X-Content-Type-Options emits no INFO row
# Mutation: TC-MAP6 -- dropping the handler-size check, or reading a strict module as legacy (WARN), lets an 83-line
#   servlet method pass a strict fresh dashboard with exit 0 (tests/scaffold-module-map.bats TC-MAP6, no skip; both observed)
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-servlet: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-servlet "$@"
