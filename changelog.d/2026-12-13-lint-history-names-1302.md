### Added — lint-history-literal-name and lint-history-id-from-name (#1302)

- New `toolbelt/lint-history-literal-name.sh [--strict] <src-root>` (WARN, advisory; issue #1302): WARNs a literal
  `historyName`: `setHistoryName(BFormat.make("<text>"))` in Java, or a `<p name="historyName" v="<text>"/>` element
  (the bog's `n=` too) of an XML, bog or palette file, with no `%` in the text. A copy resolves the same id, so the
  second copy faults `Duplicate history id` and records nothing. A pattern, a non-literal argument and an empty value
  are clean; `history-name-ok: <reason>` in a comment on the line above waives a row.
- New `toolbelt/lint-history-id-from-name.sh [--strict] <src-root>` (WARN, advisory): WARNs a `BHistoryId.make(` built
  by concatenation from `getName()`, `getDisplayName()`, a slot path or a name-like variable, in a class with no
  `BHistoryId` property that stores the id. `// history-id-name-ok: <reason>` above waives a row. One class, no data
  flow.
- Rule packages `rules/historyliteralname` and `rules/historyidfromname`; `types/logic-authoring.md` (History
  identity) names both; `tests/lint-history-literal-name.bats` HLN1-HLN3, `tests/lint-history-id-from-name.bats`
  HIN1-HIN3.
- `report-module` runs both (WARN rows relayed, no verdict row) on every artifact's `src/`.
