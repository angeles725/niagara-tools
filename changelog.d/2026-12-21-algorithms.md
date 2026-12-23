### Added — build-n4-module-kit: reference algorithms for run hours, tariff periods and sunrise (issue #1774)

- `templates/algorithms/ModuleA-rt`: three pure Java 8 classes with JUnit tests and no Niagara import. `RunHours` gives
  milliseconds on per local day and in total; `TariffTable` gives the period, time and energy per period from a table
  that is data and is refused on an overlap or a gap; `SunTimes` gives sunrise and sunset by the NOAA equations, with
  polar day and night as explicit results.
- `types/algorithms.md`: when `DiscreteTotalizerExt`, a schedule or `SunPosition` is enough, how to call each class
  from an adapter off the engine thread, and its limits.
