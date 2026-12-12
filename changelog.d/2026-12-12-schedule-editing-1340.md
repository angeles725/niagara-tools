### Added — `types/schedule-editing.md`: how an edit of a schedule reaches the station (issue #1340)

- New `build-n4-module-kit/types/schedule-editing.md`: what the stock HTML5 `ScheduleRpc.save` does (one whole copy
  merged into the live tree by name, the skip list, operator write checked once on the schedule and on no child, no
  Context so no per-slot check and no slot-map record, no server-side validation, a failed merge reported as success,
  no token or lock, live in memory until a station save, an imported schedule not refused), a table of the three
  clients (HTML5 save, component set, Workbench), eight rules for a schedule write, what 4.15.6.20 changes (save path
  classes identical, week-of-month values 13 to 15 and the 4.15.5 export gate, `METADATA` slots kept), and what was
  not run (block 1490, gaps B1490-G1 to G12). Evidence: corpus B1490 §§ 1490.3 to 1490.8.
- Routed from the `skill/SKILL.md` decision table; linked from `types/dashboard.md` § Write path and from
  `types/security.md` § 2.7; `corpus-index.md` B1490 row names the new page.
- Corrects the older corpus text on the subject (the Workbench save goes through the merge helper over Fox, and the
  station does have a write endpoint for a schedule): the page states the right picture.
- Pins: `tests/kit-schedule-editing-pins.bats`.
