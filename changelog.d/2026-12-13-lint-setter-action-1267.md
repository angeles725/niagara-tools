### Added — lint-setter-action and "Property, action or topic" in the actions guide (#1267)

- New `toolbelt/lint-setter-action.sh [--strict] <src-root>` (WARN, advisory; issue #1267). `setter-action`: a visible
  action named `set` plus an upper-case letter whose `do<Name>` handler is one slot assignment. `pulse-property`: in
  `changed(Property p, ...)`, a branch for `p == X` that sets `X` back to false (`setX(false)`,
  `set(X, BBoolean.FALSE)`, `setBoolean(X, false)`). `// setter-action-ok: <reason>` above the handler or the call
  waives a row.
- `types/actions.md` § 5a "Property, action or topic": which slot kind to use for what, and the cost of each wrong
  choice in one table (`ComplexSlotMap.java:637`, `:814`, `ComponentSlotMap.java:1366`).
- Rule package `rules/setteraction`; `tests/lint-setter-action.bats` SA1-SA4.
- `report-module` runs it (WARN rows relayed, no verdict row) on every artifact's `src/`.
