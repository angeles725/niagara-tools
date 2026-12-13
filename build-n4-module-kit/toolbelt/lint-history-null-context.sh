#!/usr/bin/env bash
# lint-history-null-context.sh — WARNs request-serving code that edits, clears or reads a history through a null-Context connection, and acks an alarm with no class check.
#
# A history connection opened with a null Context can edit or delete records with no audit record, and a clear made through it is recorded
# with no user: `update` audits only when the connection's Context has a user, `doDeleteHistory` writes Removed only for a non-null Context,
# clearAllRecords and clearOldRecords write Clear with an empty user, and with no user the permission check grants everything. A Context on
# the connection does not filter a READ: the connection checks it only for delete, clear and rename; the filters are in the callers
# (BHistoryDatabase.getRelation drops a history without operator read, the Fox history channel tests hasOperatorRead() per history). So a
# servlet that reads any history by id with a null Context reads the station's security and audit histories for any user that passes the
# service gate. BAlarmService.ackAlarm has no Context overload and its handler checks no alarm class; the platform's own consoles test
# operator write on the alarm class first. [ev: issue #1209 and its comment] [ev: code LocalDbConnection.java:105-128,293-303,359-376,400-417]
# [ev: code LocalDbConnection.java:136-157,243-249,344-349,385-390] [ev: code BLocalDbHistory.java:82-84] [ev: code BHistoryDatabase.java:76-82]
# [ev: code BHistoryChannel.java:285,417] [ev: code BAlarmService.java:395,989] [ev: corpus B1471 §1471.3.2, §1471.3.4]
# [ev: doc module-api-conformance §11g, §12 CN6, §13 F9]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only; the test-seeding recipe of
# types/moduleTest.md is not read). Java is read as code: a call in a comment, a Javadoc or a string never matches. A method is judged when its
# file serves requests (it names BWebServlet, HttpServlet, WebOp, HttpServletRequest, BIServerSideCallHandler or @NiagaraRpc) or it is a
# do<Action> handler. Rows, one per call or method:
#   history-edit        A method that opens a history connection with a null Context (getDbConnection(null), getConnection(null),
#                       (Context) null) and calls update, clearAllRecords, clearOldRecords, deleteHistory or deleteHistories. At the connection.
#   history-read        A scan or timeQuery on a connection the method opened, or a getRelation with no Context or a null one, with no
#                       hasOperatorRead() earlier in the method: resolve the history and test history.getPermissions(op).hasOperatorRead(), or
#                       read through getRelation(id, op). A read with a null Context and one with the user's Context both give the row.
#   ack-no-class-check  An ackAlarm call or invoke(ackAlarm, ...) with no check( or getPermissions( earlier in the method: look up the
#                       record's class (default class if none) and test operator write before the ack.
# Escape: a `// history-ctx-ok: <reason>` comment line directly above the line of the row; a marker with no reason, one further up, one that
# trails code and a block comment do not silence it. Advisory: WARN, never FAIL.
# Limits: one method body, names only; a connection held in a field, a read through a helper and a check in another method are not followed.
#
# Implementation: rule package go/internal/lint/rules/historynullcontext on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-history-null-context <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-history-null-context.sh [--strict] <src-root>
#   Row:  WARN  lint-history-null-context  <file>:<line>  history-edit: <Class>.<method>() opens a history connection with a null Context and calls <call>(): ... (types/security.md § 1.4)
#   Row:  WARN  lint-history-null-context  <file>:<line>  history-read: <call>() in request-serving code with no hasOperatorRead() test before it: ...
#   Row:  WARN  lint-history-null-context  <file>:<line>  ack-no-class-check: ackAlarm in request-serving code with no check( or getPermissions( on an alarm class before it: ...
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: HNC1 -- passing the user's Context to getDbConnection still WARNs the edit, or a null one is not read
# Mutation: HNC2 -- not looking for hasOperatorRead() WARNs a read of a history that was tested
# Mutation: HNC3 -- reading a file that serves no request WARNs the module's own seed code
# Mutation: HNC4 -- not looking for check( or getPermissions( WARNs an ack that tested the alarm class
# Mutation: HNC5 -- accepting a marker with no reason, or one that is not directly above, silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-history-null-context: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-history-null-context "$@"
