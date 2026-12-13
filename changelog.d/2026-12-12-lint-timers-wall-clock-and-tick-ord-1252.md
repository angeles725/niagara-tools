### Added — lint-timers: wall-clock-timer, tick-resolves-ord, wall-clock-age-purge and wall-elapsed

- `toolbelt/lint-timers.sh` gains two advisory WARN rows (issue #1252; they never change its exit status): `wall-clock-timer`, a
  `Clock.schedule` or absolute-start `Clock.schedulePeriodically` call whose time argument is a `BAbsTime` built in the same method
  (`BAbsTime.make(...)`, `Clock.time()`, `Clock.nextTopOfMinute()`, a `BAbsTime` local) in a class with no `clockChanged` override
  ("wall-clock work belongs to a TriggerSchedule; if you keep this timer, override clockChanged"); and `tick-resolves-ord`, a
  `BOrd.make(` or `.resolve(` inside the `do<Action>` handler of an action that a `Clock.schedule*` call of the class names ("use a
  link or a Subscriber, or resolve once and keep the reference"; the header says it is a judgement call). A relative periodic timer,
  a resolve in `started()` and an action no timer names are clean; `// timer-ok: <reason>` directly above a call waives either row.
  Both rows are in the lint's header; `types/logic.md` (Fixed wall-clock actions) names them with their `[CERT-doc]` citation;
  `tests/lint-timers.bats` WC1, WC2, TO1, TO2; shared `linescan.Schedules` / `ScheduledActions` (also used by `lint-job-submit-in-callback`).
- Comments on #1252: `wall-clock-timer` reads a `BAbsTime` from any source (built here, a field, a parameter) and is cleared only by a
  `clockChanged` that touches the same ticket field (an override that only logs still gives the row; one row per ticket field, at its
  first call; its text adds that `clockChanged` is not called for a daylight-saving change or a step under 1 s and that a periodic
  absolute ticket is never recomputed from now). Two more advisory rows, both judgement and waived by `// timer-ok: <reason>`:
  `wall-clock-age-purge` (a subtraction of two wall-clock reads in an `if` whose branch removes persisted state) and `wall-elapsed` (the
  same subtraction stored as a period, elapsed, duration, interval or age, or compared with a number, in a class with no `clockChanged`
  override); a query window, a stored stamp and a `Clock.ticks()` difference give no row. `tests/lint-timers.bats` WC3, WE1, WE2;
  shared `linescan.Render`.
- `report-module` already relays the WARN rows of `lint-timers`; no new member.
