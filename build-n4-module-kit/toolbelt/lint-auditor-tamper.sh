#!/usr/bin/env bash
# lint-auditor-tamper.sh — FAILs Sys.setAuditor, Nre.setSecurityAuditor or an assignment to Nre.auditor in main source (the audit trail removed from inside the VM).
#
# Any code in the station VM can remove the auditor with one call: Sys.setAuditor(null) has no permission check and Nre.auditor is a public
# static field; removing the security auditor needs only the permission SET_SECURITY_AUDITOR. No trace is left in either case. The auditor was
# shut off this way in a recorded incident. No module has a reason to change it, so that is a FAIL, not a WARN. The kit showed
# `getDbConnection(null)` only as a test-seeding recipe and never mentioned the auditor setters. [ev: issue #1209] [ev: code Sys.java:463-466]
# [ev: code Nre.java:137,1392-1399] [ev: corpus B1471 §1471.3.5 ways 4 and 5] [ev: corpus B75 §75.2]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a
# comment, a Javadoc or a string that merely contains the name never matches. A row is a reference to Sys.setAuditor or
# Nre.setSecurityAuditor (a call, a method reference or a static import) or an assignment to Nre.auditor, package-qualified
# or not, one per reference, at its line. A read of Nre.auditor gives no row. A static import of it WARNs (an assignment
# through the bare name is not read). There is NO waiver: a module that needs it is not a module. Reflection and other indirect ways
# to reach the auditor are not read.
# The same three names as a bytecode check of a built jar (so a jar nobody here wrote is checked too) is NOT part of this lint: see the issue.
# Rolling out (BUILD-LOOP § Rolling out a new FAIL lint): run it over the client modules before it gates a build; the counts are recorded in the
# changelog fragment, never a module name.
#
# Implementation: rule package go/internal/lint/rules/auditortamper on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-auditor-tamper <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-auditor-tamper.sh [--strict] <src-root>
#   Row:  FAIL  lint-auditor-tamper  <file>:<line>  Sys.setAuditor( | Nre.auditor | Nre.setSecurityAuditor( <what it does> (types/security.md § 1.4)
#   Exit: 0  clean · 1  any FAIL (--strict: also 1 on a WARN) · 3  usage/env, a root with no *.java
# Mutation: AT1 -- reading comments and strings as code FAILs a Javadoc that names the setter
# Mutation: AT2 -- dropping Nre.auditor or Nre.setSecurityAuditor from the names passes a module that removes the security auditor
# Mutation: AT3 -- reading srcTest/ and a part's test/ FAILs a test that seeds its own auditor
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-auditor-tamper: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-auditor-tamper "$@"
