### Added — lint-job-submit-in-callback

- New `toolbelt/lint-job-submit-in-callback.sh [--strict] <src-root>` (WARN, advisory; issue #1268): WARNs a one-argument `.submit(`
  on a job (a `new <Job>(...)`, or a variable typed `BJob`, `BSimpleJob`, `BRunnableJob` or a `...Job` class) inside `changed`,
  `added` or `removed` (with a `Property` parameter), the `do<Name>` handler of an action that a `Clock.schedule*` call names, a poll
  or ping callback, or a same-class method they call. A submit is an action invoke on the job service and a `BSimpleJob` runs on its
  own thread, so a submit from a callback starts one thread per event. An operator action (`doRun`) is clean; a `// job-submit-ok:
  <reason>` comment directly above the submit silences it. Rule package `go/internal/lint/rules/jobsubmitcallback`;
  `types/logic-authoring.md` § BJob submission rule names the lint; `tests/lint-job-submit-in-callback.bats` JSC1-JSC4.
- `report-module` runs `lint-job-submit-in-callback` (WARN rows relayed, no verdict row) on every artifact's `src/`.
