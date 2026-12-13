### Added — blocking calls in callbacks and a log-flood lint

- `toolbelt/lint-async-blocking.sh` (WARN; issue #1205) also judges the bodies of `changed()`, `started()`, `stopped()`,
  `atSteadyState()`, `onExecute()` and the `do<Name>` of an action that a `Clock.schedule*` call in the same class names,
  for the same blocking calls it reads in an `ASYNC` handler (`Thread.sleep(`, an HTTP call, a `bql:` resolve, a
  synchronous send). Each row names the callback. A lambda or anonymous-class body in a callback (the hand-off to a
  worker) and a `post()` override that queues an `Invocation` are not judged; the `ASYNC` rows are unchanged. Shared
  callback reader: `go/internal/lint/rules/callbacks`.
- New `toolbelt/lint-log-flood.sh [--strict] <src-root>...` (WARN, advisory; issue #1205): a log call at INFO or above
  (`LOG.info`, `warning`, `severe`, `log(Level.INFO|WARNING|SEVERE, ...)`) in `changed()`, a periodic tick or a
  per-message handler with no state-change guard (`if (state != lastState)`) around it. FINE and below, `started()` and
  `stopped()` do not WARN. Rule package `go/internal/lint/rules/logflood`; `tests/lint-log-flood.bats` LF1-LF3.
- `types/actions.md` § 2 names the callback rows; `types/observability.md` § 1 states the rate rule (log a state
  change, not every call).
- `report-module` runs `lint-async-blocking` and `lint-log-flood` (WARN rows relayed, no verdict row) on every
  artifact's `src/`, after `lint-no-forced-gc`.
