### Added — lint-status-validity

- New `toolbelt/lint-status-validity.sh [--strict] <src-root>` (WARN, advisory; issue #1259): WARNs a condition that tests `isFault()`
  and `isNull()` of one status and none of `isDown()`, `isStale()` or `isDisabled()` (a down or stale value passes as live; write
  `!getStatus().isValid()`), and an `isOk()` of a `getStatus()` chain or a `BStatus` local whose result gates a value (assigned to `ok`,
  `valid` or `good`, or tested in an `if` that skips, continues or returns: `isOk()` is `bits == 0`, so alarm and overridden make it
  false). `-rt` and `-ux` code only (srcTest/ and the -wb, -se and -doc parts are not read); an assertion is not judged;
  `// status-ok: <reason>` directly above a row waives it. Rule package `go/internal/lint/rules/statusvalidity`; `types/logic.md`
  (Gate control math on `isValid()`) names the lint with its `[CERT-doc]` citation; `tests/lint-status-validity.bats` SV1-SV5.
- `report-module` runs `lint-status-validity` (WARN rows relayed, no verdict row) on every artifact's `src/`.
- Shared: `linescan.StmtEnd` (the end of a statement), now also used by `lint-changed-self-write`.
