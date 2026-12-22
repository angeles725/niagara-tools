# MODULE-MAP — ModuleA

modularity: strict
type: library

Read this map before editing: change only the files of the concern you are changing, and add a row (or a file to
a row) in the same change as a new file. `type: library` declares a module that is depended on, never dragged onto
a palette: its `-rt` part may ship no `module.palette` (`types/utility-lib.md` § 6, `types/structure.md` § Module map).

| Concern | Part | Files | Tests | Change here when |
|---|---|---|---|---|
| limit | rt | ModuleA-rt/src/com/example/ModuleA/model/Limit.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/LimitTest.java | the range rule changes, or the library's first real class replaces it |
| plumbing | rt | ModuleA-rt/ModuleA-rt.gradle.kts; ModuleA-rt/module-include.xml; ModuleA-rt/module-permissions.xml | — | build, packaging or the wrapped library's version |
