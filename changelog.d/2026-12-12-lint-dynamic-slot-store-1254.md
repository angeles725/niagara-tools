### Added — lint-dynamic-slot-store

- New `toolbelt/lint-dynamic-slot-store.sh [--strict] <src-root>` (WARN, advisory; issue #1254): WARNs dynamic slots used as a data
  store, with two rows. `unescaped-name`: an `add(name, ...)` on `this`, no receiver or a component (a name declared `BXxx` or
  assigned from a cast, `new BXxx(` or `get(`) whose name is not a string literal, not `null` and not wrapped in `SlotPath.escape(...)`
  (a name from field text throws `IllegalNameException`). `add-in-callback`: the same add with a non-literal name and no
  `Flags.TRANSIENT` inside `changed()`, a `do<Action>` handler, a poll or message callback or a same-class method they call, in a class
  with no `remove(` call (one saved slot per event grows for ever). A collection's `add`, a map's `put`, an undeclared receiver, a literal
  or `null` name, a transient add and a class that removes are clean; `// slot-store-ok: <reason>` directly above waives an add. The
  header states the limits (one class, no data flow). Rule package `go/internal/lint/rules/dynamicslotstore`; `types/logic-authoring.md`
  (Dynamic slot names) names the lint with its `[CERT-doc]` citation; `tests/lint-dynamic-slot-store.bats` DSS1-DSS4.
- `report-module` runs `lint-dynamic-slot-store` (WARN rows relayed, no verdict row) on every artifact's `src/`.
- Shared: `linescan.Reach` (same-class call closure from seed methods, now also used by `lint-job-submit-in-callback`),
  `linescan.BareCalls` and `linescan.Declared` (also used by `lint-null-context-write`).
