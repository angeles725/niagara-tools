# MODULE-MAP — RuntimeLab

modularity: strict

Read this map before editing: change only the files of the concern you are changing, and add a row (or a file to
a row) in the same change as a new file.

| Concern | Part | Files | Tests | Change here when |
|---|---|---|---|---|
| thread-log | rt | RuntimeLab-rt/src/com/angeles/RuntimeLab/model/ThreadLog.java; RuntimeLab-rt/src/com/angeles/RuntimeLab/BLabThreadProbe.java | RuntimeLab-rt/srcTest/test/com/angeles/RuntimeLab/model/ThreadLogTest.java | the thread record of `changed()`, the plain action or the timer callback changes |
| value-log | rt | RuntimeLab-rt/src/com/angeles/RuntimeLab/model/ValueLog.java; RuntimeLab-rt/src/com/angeles/RuntimeLab/BLabCoalesce.java | RuntimeLab-rt/srcTest/test/com/angeles/RuntimeLab/model/ValueLogTest.java | what the ASYNC action logs, or how a post reaches it, changes |
| delay | rt | RuntimeLab-rt/src/com/angeles/RuntimeLab/model/Delay.java; RuntimeLab-rt/src/com/angeles/RuntimeLab/BLabSlowChanged.java; RuntimeLab-rt/src/com/angeles/RuntimeLab/BLabMonitorHold.java | RuntimeLab-rt/srcTest/test/com/angeles/RuntimeLab/model/DelayTest.java | a wait, its ceiling or the monitor hold changes |
| plumbing | rt | RuntimeLab-rt/RuntimeLab-rt.gradle.kts; RuntimeLab-rt/module-include.xml; RuntimeLab-rt/module.palette; RuntimeLab-rt/module.lexicon; RuntimeLab-rt/module-permissions.xml | — | build, packaging, palette or lexicon only |
