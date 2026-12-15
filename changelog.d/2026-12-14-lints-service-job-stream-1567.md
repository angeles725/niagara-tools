### Changed — service-job export job streams its output (#1567 F7)

- `templates/service-job` `BModuleAExportJob` writes each row through a `BufferedWriter` over the station file
  instead of collecting the whole output in a `StringBuilder`, and logs one message every
  `ModuleAExport.LOG_EVERY` (100) rows and on the last, not one per row. A cancel now leaves the rows written so
  far. `TC-SVC5` pins the shape; a pure JUnit test pins `ModuleAExport.logRow`.
