### Added — lint-ord-target-context; lint-servlet-write-guards

- New `toolbelt/lint-ord-target-context.sh [--strict] <src-root>` (WARN, advisory; issue #1257): WARNs a `canRead()`, `canWrite()` or
  `canInvoke()` asked of an `OrdTarget` resolved with no Context (`resolve(base)`, `resolve(base, null)`, `get()`, `get(base)`; a
  variable assigned in the method, or the call chain itself): the target answers true with no user, so the gate never closes. It also
  WARNs `cx.getUser().x()` or a bare `getUser().x()` in a `do<Action>` or `changed` body with no `cx != null` or `getUser() != null`
  test before it (a link or a timer reaches that code with a null Context). A target resolved with the WebOp or the action's `cx` and a
  null-tested user are clean; `// ord-context-ok: <reason>` directly above turns a row into an ADVISORY row that prints the reason (never
  counted under `--strict`). Rule package `go/internal/lint/rules/ordtargetcontext`; `types/security.md` § 4.4 names the lint with its
  `[CERT-doc]` citation; `tests/lint-ord-target-context.bats` OTC1-OTC5.
- `lint-servlet-write-guards`: a `canWrite()` asked of an OrdTarget resolved with no Context no longer counts as the target check of a
  write, so the write gets its `no-target-permission` row (golden `truth-contextless-target-1`; the lint's header says so).
- `report-module` runs `lint-ord-target-context` (WARN rows and the ADVISORY rows of a waiver relayed, no verdict row) on every artifact's `src/`.
