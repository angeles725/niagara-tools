### Added — lint-schedule-write and lint-platform-call, and the Modbus scope decision (#1554)

- New `toolbelt/lint-schedule-write.sh [--strict] <src-root>` (WARN): a `new BTimeSchedule(start, finish)` (or no argument) in
  a file that names no `effectiveValue` and no trigger schedule, because a control schedule takes its output from the first
  effective child that has one and the station ignores a range without it; and an `addSpecialEvent(` call or a
  `getSpecialEvents().add|remove|set|removeAll(` in a file with no save call, because the edit stays in memory until the
  auto-save loop runs (every hour on a Windows host, every 24 hours on a controller). A `-ux` part is left to
  `lint-dashboard-write-save`, a `-wb` part is not read for the save row; `// schedule-write-ok: <reason>` waives a row.
- New `toolbelt/lint-platform-call.sh [--strict] <src-root>` (WARN): a restart, reboot or `PlatformDaemon.make(` call in a
  request handler, RPC or `do<Action>(…, Context)` with no permission check before it (the platform service's
  `restartStation()` and `reboot()` invoke with a null Context, and a daemon session acts as a platform user that reaches
  the whole host); and a `PlatformDaemon.make(` in `changed()`, `started()`, `stopped()`, `atSteadyState()` or `onExecute()`,
  which connects on the engine thread and waits up to 60 s per message. The accepted checks are `lint-post-permission`'s
  (`postpermission.Handler` and `postpermission.Guard` are now exported for it). A `-wb` part is not read;
  `// platform-call-ok: <reason>` waives a row.
- Rule packages `go/internal/lint/rules/schedulewrite` and `platformcall`; `tests/lint-schedule-write.bats` and
  `tests/lint-platform-call.bats`. `report-module` runs both on every artifact's `src/` (a SKIP where there is no source;
  goldens re-recorded). Guides: new `types/schedules.md`, `types/platform.md` § 6.
- Modbus scope decided: no source lint. The kit holds no Modbus driver code, and the documented traps (four slot defaults,
  one worker thread per network, the slave port) are station configuration. Recorded in the new `types/drivers-modbus.md`
  with the place a check would live (`bog-audit.sh`). `corpus-index.md` gains rows for B315, B620, B626, B660, B1454 and B1469.
- Sweep over the kit's templates and fixtures, read-only: 0 rows from either lint.
