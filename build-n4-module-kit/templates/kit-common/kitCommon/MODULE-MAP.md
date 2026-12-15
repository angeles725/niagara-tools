# MODULE-MAP — kitCommon

modularity: strict
type: library

Read this map before editing: change only the files of the concern you are changing, and add a row (or a file to
a row) in the same change as a new file. `type: library` declares a module that is depended on, never dragged onto
a palette: its `-rt` part ships no `module.palette` (`types/utility-lib.md` § 6, `types/structure.md` § Module map).
Every core is a Baja-free class under `model/`; a change bumps `KitCommon.VERSION` and adds a `CHANGELOG.md` section.

| Concern | Part | Files | Tests | Change here when |
|---|---|---|---|---|
| login-screen | rt | kitCommon-rt/src/com/example/kitCommon/model/LoginScreen.java | kitCommon-rt/srcTest/test/com/example/kitCommon/model/LoginScreenTest.java | the rule that picks the login page's first screen changes |
| safe-paths | rt | kitCommon-rt/src/com/example/kitCommon/model/SafePaths.java | kitCommon-rt/srcTest/test/com/example/kitCommon/model/SafePathsTest.java | the redirect target or asset path rule changes |
| csv-cell | rt | kitCommon-rt/src/com/example/kitCommon/model/CsvCell.java | kitCommon-rt/srcTest/test/com/example/kitCommon/model/CsvCellTest.java | the formula-safe cell rule changes |
| executor | rt | kitCommon-rt/src/com/example/kitCommon/model/BoundedExecutor.java | kitCommon-rt/srcTest/test/com/example/kitCommon/model/BoundedExecutorTest.java | the bounded executor or its lifecycle changes |
| ws-grid | rt | kitCommon-rt/src/com/example/kitCommon/model/WsGrid.java | kitCommon-rt/srcTest/test/com/example/kitCommon/model/WsGridTest.java | the wire-sheet grid rule changes (cells, spacing, clamping) |
| version | rt | kitCommon-rt/src/com/example/kitCommon/model/KitCommon.java | kitCommon-rt/srcTest/test/com/example/kitCommon/model/KitCommonTest.java | a release: the version constant moves with CHANGELOG.md |
| plumbing | rt | kitCommon-rt/kitCommon-rt.gradle.kts; kitCommon-rt/module-include.xml; kitCommon-rt/module-permissions.xml | — | build, packaging or the permission list changes |
