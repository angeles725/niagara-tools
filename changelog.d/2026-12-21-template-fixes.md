### Fixed — ten defects in the module templates and fixtures (new scaffolds only)

An existing module keeps the old code: compare it with the template before you copy a fix in.

- `service-job`: the export accepts only a plain `.csv` name (it could name `config.bog`), writing `overwrite` needs
  admin, and a second export of a file that is already being exported is refused. A failed or cancelled export removes
  its temporary file.
- MinimalDash: the page keeps polling after its recovery timeout and reloads once when a read succeeds again.
- `history-chart` and MinimalDash asset servlets set the `Content-Type` from the file extension.
- `background-worker`: an operator's `submit` no longer fails when the worker writes its own `lastResult`.
- MinimalPan: `BMinimalPanOffloadTest` declares the `InterruptedException` it throws.
- `field-editor` honours read-only and disabled.
- `library-module`: the wrapper reads a JSON `null` member as `null` instead of throwing.
- `history-chart`: past the record cap the answer holds the newest records, not the oldest, and the page says so. The
  window is read newest first and the read stops at the cap.

### Changed — `run-pure-test.sh` skips station tests and uses a part's declared jars

- `--all` prints one `SKIP` line for each TestNG station test and runs the rest. It exits 3 when nothing is left to run.
- The jars that a part's `gradle.kts` declares are on the class path, taken from `~/.gradle`, and `project(":x")` adds
  the sibling part's sources and jars. A test that needs a missing jar is skipped, with the jar named,
  and the run ends in exit 3 after the other tests.
