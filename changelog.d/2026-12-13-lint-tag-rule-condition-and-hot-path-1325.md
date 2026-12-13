### Added — lint-tag-rule-condition and lint-tags-hot-path (#1325)

- New `toolbelt/lint-tag-rule-condition.sh [--strict] [--max-or <n>] <src-root>` (WARN, advisory; issue #1325): reads
  module Java and palette or XML files. `no-condition`: a `BTagRule` (or a `TagRule` / `ScopedTagRule` element) with no
  condition, which defaults to `BNever` and implies nothing. `unscoped-walk`: a `HasAncestor` or `HasRelation`
  condition in a rule that is not scoped. `or-terms`: an `Or` of more than `--max-or` terms (default 6).
  `tag-rule-ok: <reason>` above waives a row; a malformed palette is exit 3.
- New `toolbelt/lint-tags-hot-path.sh [--strict] <src-root>` (WARN, advisory): `.tags().get(`, `.tags().contains(` or
  `.relations()` inside `changed()`, a timer handler, a poll callback, a method they call, or a loop body (a loop in
  `started()` and the other lifecycle methods is clean). `// tags-hot-path-ok: <reason>` above waives a row.
- Both advisory until a lab figure exists for the cost (gap B1488-G1). Rule packages `rules/tagrulecondition` and
  `rules/tagshotpath`; `types/logic.md` (Ship a tag dictionary) names them; `tests/lint-tag-rule-condition.bats`
  TRC1-TRC4, `tests/lint-tags-hot-path.bats` THP1-THP4.
- Shared: `linescan.Callbacks` and `linescan.Enclosing` (moved from `lint-job-submit-in-callback`, behaviour
  unchanged) and `linescan.Loops` (also used by `lint-job-result-cap`).
- `report-module` runs both (WARN rows relayed, no verdict row) on every artifact's `src/`.
