# MODULE-MAP — ModuleA

modularity: strict
type: library

Read this map before editing: change only the files of the concern you are changing, and add a row (or a file to
a row) in the same change as a new file. `type: library` declares that the `-rt` part is depended on (by the `-ux`
part) and registers no type, so it ships no `module.palette` (`types/utility-lib.md` § 6, `types/structure.md` § Module map).

| Concern | Part | Files | Tests | Change here when |
|---|---|---|---|---|
| history-decisions | rt | ModuleA-rt/src/com/example/ModuleA/history/model/HistoryRequest.java; ModuleA-rt/src/com/example/ModuleA/history/model/RollupPlan.java; ModuleA-rt/src/com/example/ModuleA/history/model/PointBudget.java; ModuleA-rt/src/com/example/ModuleA/history/model/SeriesBuilder.java | ModuleA-rt/srcTest/test/com/example/ModuleA/history/model/HistoryRequestTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/history/model/RollupPlanTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/history/model/PointBudgetTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/history/model/SeriesBuilderTest.java | an allowed range, the point budget, the rollup steps or the record cap changes |
| history-read | rt | ModuleA-rt/src/com/example/ModuleA/history/HistoryReader.java; ModuleA-rt/src/com/example/ModuleA/history/model/HistoryAnswer.java; ModuleA-rt/src/com/example/ModuleA/history/model/HistoryJson.java | ModuleA-rt/srcTest/test/com/example/ModuleA/history/model/HistoryAnswerTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/history/model/HistoryJsonTest.java | the history connection, the permission test or the cursor loop (station-only: no pure test reaches Baja), a status, an error text or a response field changes (a response field: js/contract.json and the chart spec in the same change) |
| api-routing | ux | ModuleA-ux/src/com/example/ModuleA/ux/route/BModuleAHistoryServlet.java; ModuleA-ux/src/com/example/ModuleA/ux/route/HistoryRoute.java | ModuleA-ux/srcTest/test/com/example/ModuleA/ux/route/HistoryRouteTest.java; ModuleA-ux/srcTest/test/com/example/ModuleA/ux/route/HistoryContractTest.java | a route, a request guard or a header changes |
| frontend-data | ux | ModuleA-ux/src/rc/js/config.js; ModuleA-ux/src/rc/js/services/api.js; ModuleA-ux/src/rc/js/chart-store.js; ModuleA-ux/src/rc/js/contract.json | ModuleA-ux/srcTest/rc/spec/ModuleAChartSpec.js | the request guard, the abort on a range change, the point budget, the poll or the session end changes |
| frontend | ux | ModuleA-ux/src/rc/index.html; ModuleA-ux/src/rc/js/main.js; ModuleA-ux/src/rc/js/components/chart.js | ModuleA-ux/srcTest/rc/spec/ModuleAChartSpec.js | the markup or the drawing changes |
| plumbing | rt, ux | ModuleA-rt/ModuleA-rt.gradle.kts; ModuleA-rt/module-include.xml; ModuleA-rt/module-permissions.xml; ModuleA-ux/ModuleA-ux.gradle.kts; ModuleA-ux/module-include.xml; ModuleA-ux/module.palette; ModuleA-ux/module.lexicon; ModuleA-ux/module-permissions.xml | — | build, packaging, palette or lexicon only |
