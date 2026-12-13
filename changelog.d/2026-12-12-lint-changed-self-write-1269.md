### Added — lint-changed-self-write

- New `toolbelt/lint-changed-self-write.sh [--strict] <src-root>` (WARN, advisory; issue #1269): inside `changed(Property p, ...)`,
  WARNs a branch for a property `X` (`p == X`, `X == p`, `p.equals(X)`, `X.equals(p)`) that writes `X` back (`setX(...)` or
  `set(X, ...)`, directly or through one same-class helper) with no comparison against `getX()` before the call, and two branches that
  write each other. `changed()` runs on the stack of the set, so a write of a different value calls it again until the stack
  overflows, an `Error` that `catch (Exception)` does not stop. A guard (`!=`, `!equals`, a deadband) and a write of another
  property are clean; a `// self-write-ok: <reason>` comment directly above silences a call. Rule package
  `go/internal/lint/rules/changedselfwrite`; `types/logic.md` (changed() dispatch rule) names the lint with its `[CERT-doc]`
  citation; `tests/lint-changed-self-write.bats` CSW1-CSW4.
- `report-module` runs `lint-changed-self-write` (WARN rows relayed, no verdict row) on every artifact's `src/`.
