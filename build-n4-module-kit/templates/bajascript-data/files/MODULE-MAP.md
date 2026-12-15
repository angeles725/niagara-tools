# MODULE-MAP — ModuleA

modularity: strict

Read this map before editing: change only the files of the concern you are changing, and add a row (or a file to
a row) in the same change as a new file.

| Concern | Part | Files | Tests | Change here when |
|---|---|---|---|---|
| point-list | rt | ModuleA-rt/src/com/example/ModuleA/BModuleADataPanel.java; ModuleA-rt/src/com/example/ModuleA/model/PanelPoints.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/PanelPointsTest.java | the panel's slot, the server-side call, the rule for an accepted ORD or the cap on points changes |
| watch-view | ux | ModuleA-ux/src/com/example/ModuleA/ux/BModuleADataView.java; ModuleA-ux/src/rc/js/ModuleAWatch.js; ModuleA-ux/src/rc/js/watchShape.js | ModuleA-ux/srcTest/rc/spec/ModuleAWatch.test.js; ModuleA-ux/srcTest/rc/spec/watchShape.test.js | the widget, its BajaScript calls, the rows it draws or the view's registration changes (keep the cap equal to PanelPoints.MAX_POINTS) |
| plumbing | rt, ux | ModuleA-rt/ModuleA-rt.gradle.kts; ModuleA-rt/module-include.xml; ModuleA-rt/module.palette; ModuleA-rt/module.lexicon; ModuleA-rt/module-permissions.xml; ModuleA-ux/ModuleA-ux.gradle.kts; ModuleA-ux/module-include.xml; ModuleA-ux/module.lexicon; ModuleA-ux/module-permissions.xml | — | build, packaging, palette or lexicon only |
