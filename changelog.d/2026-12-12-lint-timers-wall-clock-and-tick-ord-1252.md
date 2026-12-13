### Added — lint-timers: wall-clock-timer and tick-resolves-ord

- `toolbelt/lint-timers.sh` gains two advisory WARN rows (issue #1252; they never change its exit status): `wall-clock-timer`, a
  `Clock.schedule` or absolute-start `Clock.schedulePeriodically` call whose time argument is a `BAbsTime` built in the same method
  (`BAbsTime.make(...)`, `Clock.time()`, `Clock.nextTopOfMinute()`, a `BAbsTime` local) in a class with no `clockChanged` override
  ("wall-clock work belongs to a TriggerSchedule; if you keep this timer, override clockChanged"); and `tick-resolves-ord`, a
  `BOrd.make(` or `.resolve(` inside the `do<Action>` handler of an action that a `Clock.schedule*` call of the class names ("use a
  link or a Subscriber, or resolve once and keep the reference"; the header says it is a judgement call). A relative periodic timer,
  a resolve in `started()` and an action no timer names are clean; `// timer-ok: <reason>` directly above a call waives either row.
  Both rows are in the lint's header; `types/logic.md` (Fixed wall-clock actions) names them with their `[CERT-doc]` citation;
  `tests/lint-timers.bats` WC1, WC2, TO1, TO2; shared `linescan.Schedules` / `ScheduledActions` (also used by `lint-job-submit-in-callback`).
- `report-module` already relays the WARN rows of `lint-timers`; no new member.
