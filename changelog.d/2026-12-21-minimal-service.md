### Changed — `scaffold-module.sh --type service` emits a minimal service

- `scaffold-module.sh --type service` now emits a minimal service (the service class, one pure class with its test, no
  `kitCommon` dependency). The export-job sample it emitted before is `--with-sample export` (#1747).
