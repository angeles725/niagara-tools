### Fixed — verify-module no longer passes a jar whose sources or classes it did not read

- `--require-src` fails (exit 1) when the jar's `<jar basename>/src` is not there, unless `MODULE-MAP.md` declares that part empty; before, every source check was skipped and the run passed. `report-module.sh --ready` passes `--require-src`, so it applies there too (#1817).
- The `bytecode` row reads each class whole, so an entry with a bad CRC FAILs as unreadable (#1817).
