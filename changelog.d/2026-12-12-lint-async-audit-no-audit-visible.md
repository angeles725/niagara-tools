### Added — actions that leave the audit trail: lint-async-audit and lint-no-audit-visible

- New `toolbelt/lint-async-audit.sh [--strict] <src-root>...` (WARN, advisory; issue #1208, the lint for rule A6): an
  action declared through `@NiagaraAction` with `Flags.ASYNC` and without `Flags.HIDDEN`, in a class with no
  `post(Action, ...)` override that queues `new Invocation(this, action, arg, cx)` (last argument the Context parameter).
  On the default `post()` the queued run has a null Context and the framework writes no audit record, even for a
  logged-in user (`EngineUtil.java:33-35`); an override that keeps the Context is permission-checked and audited
  (`Invocation.java:24-26`). A handler that calls `getAuditor()` or builds an `AuditEvent` writes its own record and
  clears the row; an override that queues an `Invocation` without the Context still WARNs. Rule package
  `go/internal/lint/rules/asyncaudit`; `tests/lint-async-audit.bats` AA1-AA4.
- New `toolbelt/lint-no-audit-visible.sh [--strict] <src-root>...` (FAIL; issue #1208): `Flags.NO_AUDIT` on an action
  without `Flags.HIDDEN`, and on any `@NiagaraProperty` (a hidden timer callback `HIDDEN | ASYNC | NO_AUDIT` passes).
  `// lint-no-audit-visible: waived <reason>` on the slot's line or the comment line above turns the row into a WARN that
  prints the reason; a marker with no reason waives nothing. Named flags only, never numeric values. Rule package
  `go/internal/lint/rules/noauditvisible`; `tests/lint-no-audit-visible.bats` NAV1-NAV4. Rollout (`BUILD-LOOP.md`
  "Rolling out a new FAIL lint"): the sweep over the client module sources gave 27 source roots, 0 FAIL rows and 0 WARN rows,
  so no module fails on its next build and no ticket is owed; the kit's fixtures and templates are clean.
- `types/actions.md` § 2 states that an `ASYNC` action on the default `post()` is not audited and that an override keeping
  the Context is; `types/actions.md` § 3 and `types/security.md` § 2.4 name the lints (§ 2.4 now says "the default
  `post()`" where it said `post()`).
- `report-module` runs `lint-async-audit` (WARN rows) and `lint-no-audit-visible` (FAIL and WARN rows) on every
  artifact's `src/`, after `lint-log-flood`.
