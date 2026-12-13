#!/usr/bin/env bash
# lint-spy-page.sh — WARNs a spy page that is registered and never removed, one that uses the 4.14 CSRF helpers, and one that changes state.
#
# A module adds its page to the platform's spy root in started(); SpyDir.add is a map.put plus a list.add, so a component that stops and starts leaves a
# duplicate index row and a page object that outlives it, and remove(name) exists. In 4.14.0.162 the CSRF helpers of SpyWriter build the GET link every
# state-changing stock page uses; in 4.15.6.20 addCsrfToken throws. A page is written on the Jetty request thread for a super user, so a state change from it
# has no operator permission check and no audit of a component action. [ev: issue #1290] [ev: code SpyDir.java:40-56] [ev: code SpyWriter.java:169]
# [ev: corpus B1484 §1484.2] [ev: corpus B1484 §1484.6] [ev: corpus B1484 §1484.8]
#
# Scans *.java under <src-root> (a -rt or -ux part), dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a
# call in a comment, a Javadoc or a string never matches. Three rows:
#   - spy-root-no-remove: a Spy.ROOT.add(<name>, ...) whose class has no Spy.ROOT.remove(<same name>) in stopped(), serviceStopped() or a same-class method they
#     call. The name is compared as token text (a literal against a literal, a constant against the same constant).
#   - spy-csrf-helper: a call of addCsrfToken, verifyNameAndCsrfToken or getNameWithoutCsrfToken. A spy page shows state, and an action is a component action.
#   - spy-mutation: inside write(SpyWriter) of a class that extends Spy or SpyDir (or an anonymous Spy), or inside spy(SpyWriter) of a component: a call named
#     set<Upper>, .invoke(, .post(, System.gc(, Runtime.getRuntime().gc(, new FileWriter(, new FileOutputStream(, new RandomAccessFile( or Files.write,
#     newBufferedWriter, newOutputStream, delete, move, copy. add( and remove( are left out of this version: too common on local lists. super.spy(out) alone is clean;
#     the same call outside a spy method is clean.
# The three rows are judgement. Escape: a `// spy-page-ok: <reason>` comment line directly above the line (a singleton service whose page lives for the whole VM is a
# reason for row 1); a marker with no reason, one that trails code and one further up do not. Advisory: WARN, never FAIL.
# Limits (names only, no types resolved): a page registered through a helper of another class is not seen.
#
# Implementation: rule package go/internal/lint/rules/spypage on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-spy-page <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-spy-page.sh [--strict] <src-root>
#   Row:  WARN  lint-spy-page  <file>:<line>  spy-root-no-remove: Spy.ROOT.add(<name>, ...) has no Spy.ROOT.remove(<name>) in stopped() or serviceStopped(): ...
#         WARN  lint-spy-page  <file>:<line>  spy-csrf-helper: <helper>( builds the 4.14 GET-link gate; in 4.15.6.20 addCsrfToken throws ...
#         WARN  lint-spy-page  <file>:<line>  spy-mutation: <call> inside write(SpyWriter) of <class>: a spy page never changes state ...
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: SP1 -- dropping the remove search WARNs the page that is removed in stopped(), or by a helper it calls
# Mutation: SP2 -- reading only the add call misses the CSRF helpers of a page that is removed correctly
# Mutation: SP3 -- reading every method, not only write(SpyWriter) and spy(SpyWriter), WARNs a setter called outside a spy method
# Mutation: SP4 -- accepting a marker with no reason, or one that is not directly above, silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-spy-page: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-spy-page "$@"
