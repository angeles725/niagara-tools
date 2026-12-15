# Schedules from module code — the two writes that get lost, and what the kit's lint reads

A module that builds or edits a schedule in Java (a service that loads holidays, a tool that opens a weekly range) can
write one that the station ignores, or one that the disk never receives. This page states the two rules the kit checks
and the ones it leaves out. The save RPC of the HTML5 editor, its permission checks and its races are in
`types/schedule-editing.md`; this page is the Java side. `[ev: issue #1554]` `[ev: issue #1340]`

**Markers:** `[CERT]` a code line read · `[CERT-doc]` a help or kit line · `[INFER]` derived, not run.

## 1 · A time range needs its `effectiveValue`

A control schedule finds its output by searching its child schedules, in order, for the first effective one that has a
dynamic property named `effectiveValue`; the value may be several levels deep. A range with none is not an output.
`[CERT-doc]` `niagara-help/versions/4.15.6.20/devguide-clean/schedule.txt:22`: "it will be necessary to assign an
effective value". A lab run on 4.15.6.20 agrees: a range sent without one left `out` unchanged.
`[ev: corpus B1490 §1490.7.2]`

- `new BTimeSchedule(start, finish)` and `new BTimeSchedule()` make a range with no value; the three-argument
  constructor and `BDaySchedule.add(start, finish, value)` set it. `[CERT]` `[ev: code BTimeSchedule.java:56-61]`
  `[ev: code javax/baja/schedule/BDaySchedule.java:53-57]`
- A trigger schedule has no output: `BDaySchedule.addTrigger(hour, min)` builds the two-argument range on purpose, so a
  file that names `BTriggerSchedule` or `addTrigger` is not read for this row. `[CERT]`
  `[ev: code javax/baja/schedule/BDaySchedule.java:59-61]`

`toolbelt/lint-schedule-write.sh <src-root>` WARNs each `new BTimeSchedule(` with no argument or two, in main sources,
when the file names no `effectiveValue` (an identifier such as `setEffectiveValue`, or a string) and no trigger
schedule. `[CERT-doc]` `niagara-help/versions/4.15.6.20/devguide-clean/schedule.txt:22`. Not documented by Tridium
(`lint-schedule-write`): the lint's file-level reading of "the value is set somewhere in this file", which is the kit's.
Escape, with a reason: `// schedule-write-ok: <reason>` on the line above.

## 2 · A special event is live, not saved

`BWeeklySchedule.addSpecialEvent(name, event)` adds a child of `specialEvents` to the live component; nothing writes the
station to disk. The auto-save loop wakes every 60 s and saves when more than the frequency has passed: the slot
defaults to one hour, and the help gives every hour for a Windows host and every 24 hours for a controller. So an event
can wait that long in memory, and a power cut or a restore from a backup in that window loses it `[INFER]` for the
consequence. `[CERT]` `[ev: code BWeeklySchedule.java:76-78]` `[ev: code BSystemPlatformService.java:385-390]`
`[ev: corpus B1490 §1490.5.1]`

`toolbelt/lint-schedule-write.sh <src-root>` WARNs each `addSpecialEvent(` call and each `getSpecialEvents().add`,
`remove`, `set` or `removeAll` in a file that has no save call (`save`, `saveAsync`, `doSave`, `saveStation` or a
`BStation.save` reference): call the station save after the batch (`types/schedule-editing.md` § 3 rule 8). `[CERT-doc]`
`niagara-help/versions/4.15.6.20/guides-clean/Platform/platform-PlatformServiceContainer.txt:43`. Not documented by
Tridium (`lint-schedule-write`): "a save in the same file", which is the kit's proxy for "this batch is saved". A save
in another class of the module is not seen: say so with `// schedule-write-ok: <reason>`.

A `-ux` part is left to `lint-dashboard-write-save` (a FAIL, module-wide: `types/dashboard.md` § Write path) and a `-wb`
part is Workbench client code, which writes over Fox and does not own the save.

## 3 · What the lint does not read, and why

| Pattern | Why it is not a lint | Where it is |
|---|---|---|
| Compare `lastModified` before you write | needs the live slot and a second read; nothing in source says whether a read happened first | `types/schedule-editing.md` § 3 rule 3 |
| A past-ending event vanishes (`cleanupExpiredEvents`) | depends on a runtime date and a slot value | `types/schedule-editing.md` § 3 rule 6 |
| A numeric, enum or string schedule with no default output | a null default is the design: the linked point relinquishes (Boolean defaults to false) `[ev: corpus B1335 §1335.1]` | `types/logic-authoring.md` |
| A hand-made `Clock.schedule` for fixed wall-clock times | a design choice, not a defect; a `TriggerSchedule` is the operator-editable alternative `[ev: corpus B1335 §1335.3]` | `types/logic.md` |
| A trigger time inside the hour skipped at spring-forward | fires neither `trigger` nor `triggerMissed` that day `[ev: corpus B1469 §1469.2]`; a station-time fact, not source | corpus only |
