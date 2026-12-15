# MODULE-MAP — ModuleA

modularity: strict

Read this map before editing: change only the files of the concern you are changing, and add a row (or a file to
a row) in the same change as a new file.

| Concern | Part | Files | Tests | Change here when |
|---|---|---|---|---|
| worker | rt | ModuleA-rt/src/com/example/ModuleA/BModuleAWorker.java; ModuleA-rt/src/com/example/ModuleA/model/BoundedWorkQueue.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/BoundedWorkQueueTest.java | the worker's slots, its hand-off, its start and stop, the work an item does, or the queue's bound, drop counting or wait rules change |
| plumbing | rt | ModuleA-rt/ModuleA-rt.gradle.kts; ModuleA-rt/module-include.xml; ModuleA-rt/module.palette; ModuleA-rt/module.lexicon; ModuleA-rt/module-permissions.xml | — | build, packaging, palette, lexicon or the permission request only |
