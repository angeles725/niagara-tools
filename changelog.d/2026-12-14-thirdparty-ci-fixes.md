### Fixed — third-party lint keeps the report floor contract; decision row and quickref cards

- `report-module`: a built jar that is not a zip makes `lint-third-party-jar` exit 3; the report now shows a SKIP row
  carrying the lint's own line instead of an ERROR, so a floor with no `.deploy-baseline` ends INCOMPLETE (exit 4)
  again and `--first-deploy` still ends CLEAN. Any other exit 3 of the lint stays an ERROR row.
- `skill/SKILL.md`: the third-party libraries decision row names `library` in its Scaffold cell and offers
  `--type third-party` inside the parenthesis, the shape the decision-table check reads.
- `quickref/library.md` regenerated with `gen-quickref.sh` from the changed guides.

Refs #1581
