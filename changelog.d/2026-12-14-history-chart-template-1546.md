### Added — history-chart template: a history window endpoint, a JS client with a request guard (#1546)

- `scaffold-module.sh --type history-chart` emits an `-rt` reader and a `-ux` servlet and page over the library fixture.
- Java 8 `HistoryReader` pushes the range to the database with `timeQuery`, passes the caller's Context, tests operator
  read, closes the connection, the cursor and the history; the `HistoryRequest`, `RollupPlan`, `SeriesBuilder` and
  `PointBudget` classes hold the range allow-list, the rollup choice, the record cap and the point budget, Baja-free.
- JS client: one read in flight, an abort on a range change, a point budget, a self-scheduled `setTimeout` poll
  and a stop on a lost session; a node spec pins each with a mocked `fetch`.
- `types/queries.md` § 10 names the template and the rules each class pins.
