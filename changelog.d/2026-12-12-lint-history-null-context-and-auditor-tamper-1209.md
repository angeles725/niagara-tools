### Added — lint-history-null-context, lint-auditor-tamper

- New `toolbelt/lint-history-null-context.sh [--strict] <src-root>` (WARN, advisory; issue #1209 and its comment): in request-serving code
  (a servlet, an RPC, a `do<Action>`) WARNs `history-edit` (a history connection opened with a null Context, then `update`,
  `clearAllRecords`, `clearOldRecords`, `deleteHistory` or `deleteHistories`: no audit record, a clear recorded with no user),
  `history-read` (a `scan`, `timeQuery` or context-less `getRelation` with no `hasOperatorRead()` before it: a Context on the
  connection does not filter a read) and `ack-no-class-check` (an `ackAlarm` or `invoke(ackAlarm, ...)` with no `check(` or
  `getPermissions(` before it). A file that serves no request, srcTest/ and a tested history or alarm class are clean;
  `// history-ctx-ok: <reason>` directly above waives a row. Rule package `go/internal/lint/rules/historynullcontext`.
- New `toolbelt/lint-auditor-tamper.sh [--strict] <src-root>` (FAIL; issue #1209): any reference to `Sys.setAuditor`, `Nre.auditor` or
  `Nre.setSecurityAuditor` in main source removes the audit trail from inside the VM with no trace; a string or comment that merely
  contains the name, test sources and `getAuditor` are clean; there is no waiver. Rule package `go/internal/lint/rules/auditortamper`.
  Rolled out per `BUILD-LOOP.md` (a new FAIL lint ships with a sweep): run over the 10 client trees it gave 0 FAIL rows, so no module
  fails its next build and no ticket is owed (counts only; the same trees give 6 `lint-history-null-context` WARN rows).
- `types/security.md` § 1.4 (new) names both lints as shipped with their `[CERT-doc]` citation and the doctrine line (a history edit,
  clear or delete made for a user passes that user's Context); `tests/lint-history-null-context.bats` HNC1-HNC5,
  `tests/lint-auditor-tamper.bats` AT1-AT3.
- `report-module` runs both (`lint-history-null-context`: WARN rows relayed, no verdict row; `lint-auditor-tamper`: FAIL rows relayed,
  no verdict row) on every artifact's `src/`.
- Not in this change: the bytecode check of the same three names in the module gate (a jar nobody here wrote); it needs
  `go/internal/verifymodule` and `go/internal/jarversion`, outside this unit's edit surface (issue #1209 stays open for it).
