### Added — lint-job-result-cap (#1328)

- New `toolbelt/lint-job-result-cap.sh [--strict] <src-root>` (WARN, advisory; issue #1328): WARNs an `add(` on the
  job itself (two, three or five arguments) inside a `for`, `while`, `do` or `forEach(` of a class that extends
  `BSimpleJob` or `BJob` (or a same-file subclass), when the class names no cap and the loop is not bounded. A cap is
  a `max`/`limit`/`cap` identifier or a break or return under an if that compares with a number; a loop is bounded by a
  number or an upper-case constant. Finished jobs of a type are swept only when another job is submitted.
- Clean: a cap constant, a `maxResults` slot, a break on a count, a fixed number of children, a collection's `add`, a
  class that is no job. `// job-cap-ok: <the bound>` directly above the add waives it; a bare marker does not.
- Rule package `go/internal/lint/rules/jobresultcap`; `types/logic-authoring.md` (Job results);
  `tests/lint-job-result-cap.bats` JRC1-JRC4.
- `report-module` runs `lint-job-result-cap` (WARN rows relayed, no verdict row) on every artifact's `src/`.
