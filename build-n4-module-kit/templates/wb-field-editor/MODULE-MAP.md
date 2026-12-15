# MODULE-MAP — ModuleA

modularity: strict

Read this map before editing: change only the files of the concern you are changing, and add a row (or a file to
a row) in the same change as a new file.

| Concern | Part | Files | Tests | Change here when |
|---|---|---|---|---|
| range-value | rt | ModuleA-rt/src/com/example/ModuleA/BModuleARange.java; ModuleA-rt/src/com/example/ModuleA/BModuleABand.java; ModuleA-rt/src/com/example/ModuleA/model/RangeRule.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/RangeRuleTest.java | the range's slots or defaults, the component that holds it, or the rule that decides a legal range change |
| range-editor | wb | ModuleA-wb/src/com/example/ModuleA/wb/BModuleARangeFE.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/RangeRuleTest.java | the editor's layout, its modified wiring or what it saves changes (Workbench only: the pure test covers the rule, not the widgets) |
| plumbing | rt, wb | ModuleA-rt/ModuleA-rt.gradle.kts; ModuleA-rt/module-include.xml; ModuleA-rt/module.palette; ModuleA-rt/module.lexicon; ModuleA-rt/module-permissions.xml; ModuleA-wb/ModuleA-wb.gradle.kts; ModuleA-wb/module-include.xml; ModuleA-wb/module.lexicon; ModuleA-wb/module-permissions.xml | — | build, packaging, palette or lexicon only |
