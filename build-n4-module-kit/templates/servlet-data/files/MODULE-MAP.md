# MODULE-MAP — ModuleA

modularity: strict

Read this map before editing: change only the files of the concern you are changing, and add a row (or a file to
a row) in the same change as a new file.

| Concern | Part | Files | Tests | Change here when |
|---|---|---|---|---|
| data-api | rt | ModuleA-rt/src/com/example/ModuleA/BModuleADataServlet.java; ModuleA-rt/src/com/example/ModuleA/model/DataAccess.java; ModuleA-rt/src/com/example/ModuleA/model/DataQuery.java; ModuleA-rt/src/com/example/ModuleA/model/DataReply.java; ModuleA-rt/src/com/example/ModuleA/model/DataRoute.java; ModuleA-rt/src/com/example/ModuleA/model/JsonOut.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/DataAccessTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/model/DataQueryTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/model/DataReplyTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/model/JsonOutTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/model/DataRouteTest.java | a route, a bound on the query, a permission decision, the reply shape or the size cap changes |
| plumbing | rt | ModuleA-rt/ModuleA-rt.gradle.kts; ModuleA-rt/module-include.xml; ModuleA-rt/module.palette; ModuleA-rt/module.lexicon; ModuleA-rt/module-permissions.xml | — | build, packaging, palette or lexicon only |
