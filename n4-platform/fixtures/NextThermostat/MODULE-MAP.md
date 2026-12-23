# MODULE-MAP — NextThermostat

modularity: strict

| Concern | Part | Files | Tests | Change here when |
|---|---|---|---|---|
| cooling | rt | NextThermostat-rt/src/com/angeles/NextThermostat/BNextThermostat.java; NextThermostat-rt/src/com/angeles/NextThermostat/model/CoolingDemand.java | NextThermostat-rt/srcTest/test/com/angeles/NextThermostat/CoolingDemandTest.java | thresholds, status policy or slot callbacks change |
| plumbing | rt | NextThermostat-rt/NextThermostat-rt.gradle.kts; NextThermostat-rt/module-include.xml; NextThermostat-rt/moduleTest-include.xml; NextThermostat-rt/module.palette; NextThermostat-rt/module.lexicon; NextThermostat-rt/module-permissions.xml | — | module metadata, build, palette or labels change |
