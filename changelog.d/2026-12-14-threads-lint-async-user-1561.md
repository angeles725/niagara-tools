### Added — lint-ord-target-context: cx.getUser() in an ASYNC handler is its own row (#1561)

- `toolbelt/lint-ord-target-context.sh` has a third row: `cx.getUser()` read, with no null test, in the `do<Name>` of an
  `ASYNC` action of a class with no `post()` override that queues `new Invocation(this, action, arg, cx)`. The default
  `post()` drops the Context and the engine runs the queued action with a null one, so the read throws. The row replaces
  the general row-2 message on that line; every other row and message is unchanged. `// ord-context-ok: <reason>` waives it.
- `asyncaudit.KeepsContext` is exported for it; golden case `async`, `tests/lint-ord-target-context.bats` OTC6.
- Already in the kit, so not repeated: `.resolve(base, null)` followed by `canRead()`/`canWrite()` (row 1 of the same
  lint), `linkTo(`/`new BLink(` without `checkLink(` (`lint-code-link-check`, #1253) and the `changed()`/`started()`
  rows of `lint-async-blocking` (#1205).
- Sweep over the kit's templates, fixtures and labs, read-only: 0 rows.
