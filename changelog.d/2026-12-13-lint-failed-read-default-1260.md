### Added — lint-failed-read-default and the not-ok input rule (#1260)

- New `toolbelt/lint-failed-read-default.sh [--strict] <src-root>` (WARN, advisory; issue #1260): in a method that
  returns a number and reads a status value, a `return 0`, `0.0` or `0.0f` (or a ternary arm of it) in a branch for
  `== null`, `isFault()`, `isNull()`, `isDown()`, `isStale()`, `isDisabled()` or `!isValid()` WARNs; `return NaN` and
  a zero with no status branch are clean. The row names the two exits: return NaN or `Optional.empty()` and decide at
  the caller. `// failed-read-ok: <reason>` above the return turns the row into an INFO row that prints the reason.
- `types/logic.md` (Tridium rt idioms): "a control decision never treats a not-ok input as a number", citing
  `BStatus.java:287-294` and blocks B1107 and B1141.
- Rule package `rules/failedreaddefault`; `tests/lint-failed-read-default.bats` FRD1-FRD3.
- `report-module` runs it (WARN rows relayed, no verdict row) on every artifact's `src/`.
