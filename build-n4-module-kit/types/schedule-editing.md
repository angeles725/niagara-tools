# Editing a schedule from a module: what the stock save does, and what to do instead

Module code that builds a time range or edits special events is checked by `lint-schedule-write`; the rules and
their evidence are in [schedules.md](schedules.md). `[ev: issue #1554]`

A module that edits schedules (a dashboard, an integration, a scripted tool) chooses between writing slots one by one
and calling the stock save of the HTML5 editor. The two differ in permission checks, audit records, validation,
concurrency and durability, and the stock save does less than its button suggests. This page states what the save
does, with its source line and marker, and the rules for a write that does not lose someone else's edit.
`[ev: corpus B1490 §1490.1]` `[ev: issue #1340]`

**Versions.** Every code line below is read on **4.14.0.162** `[CERT]`. 4.15.6.20 has no decompiled corpus: its
classes of the save path were compared by `javap -c` (§ 4), so a line that rests on 4.14.0.162 alone says so.
**Markers:** `[CERT]` a code line read · `[CERT-doc]` a help or kit line · `[CERT-live]` a station run · `[INFER]`
derived, not run. Nothing here was run on a station, except the one line marked `[CERT-live]`.

An older corpus text on this subject is wrong in two places: it routes the Workbench save through the snapshot
handler, and it says the station has no write endpoint for a schedule. The station has one, the RPC below
`[ev: corpus B1490 §1490.1]` (corpus B1490, Corrections owed).

## 1 · Three clients, three different writes

| | HTML5 save (`ScheduleRpc.save`) | component set (BOX or Fox `set` on a slot) | Workbench Scheduler |
|---|---|---|---|
| Unit of one write | the whole schedule copy, merged into the live tree by name | one `set` per weekday (the whole `DaySchedule`), one `set` for the events list | the same merge, over Fox (`auditableCopyFrom`) |
| Permission test | operator write on the schedule, twice; nothing per slot | per slot, in the slot map, when the Context carries the user: operator slot needs operator write, any other slot admin write; the seven day slots are not operator slots `[INFER]` | operator write on the schedule over Fox; the Workbench `BScheduler` also checks `specialEvents` |
| Audit record | the helper's own `Changed`, `Added`, `Removed`, `Renamed`, `Reordered`, when the Context has a user name | the slot map's `Changed` per set | the same helper's records |
| Server-side validation | none beyond decoding | none | the Workbench field editors validate |
| Race window | everything changed since your read | one day, or the events list | like the browser |
| Rollback | none: keep your own copy | inverse sets | none |

All `[CERT]` for the rows read in code; the permission cell of the component set is `[INFER]` (no run showed a
refused day slot). `[ev: corpus B1490 §1490.7.1]`
`[ev: organized/baja/baja/vineflower/com/tridium/sys/schema/ComplexSlotMap.java:656-668]`

## 2 · What the HTML5 save does

- **Shape.** The browser fetches one unmounted copy with `getSnapshot` and sends the whole edited copy to
  `save(sourceOrd, bson)`; it makes no `set`, `add` or `invoke` on the schedule. The station merges the copy into the
  live tree **by name** (`ScheduleUtil.stationSideAuditableCopyFrom`): a simple value is set, a same-type child is
  recursed into, a live child the copy lacks is **removed**, a new child is added as `name?`, then the children are
  reordered into the copy's order. The merge never takes `outSource`, `out`, `in`, `nextValue`, `nextTime`,
  `nextTrigger`, `lastTrigger` or the incoming `lastModified` from the copy. `[CERT]` `[ev: corpus B1490 §1490.3.3]`
  `[ev: organized/schedule/schedule-ux/vineflower/com/tridium/schedule/ux/rpc/BScheduleRpc.java:124-146]`
  `[ev: organized/schedule/schedule-rt/vineflower/com/tridium/schedule/BScheduleSnapshotHandler.java:55-69]`
  `[ev: organized/schedule/schedule-rt/vineflower/com/tridium/schedule/ScheduleUtil.java:25]`
  `[ev: organized/schedule/schedule-rt/vineflower/com/tridium/schedule/ScheduleUtil.java:207-345]`
- **Permission.** All nine RPC methods are `unrestricted` at the annotation, so the dispatcher checks nothing;
  `save` checks operator write on the schedule the ORD names, once in the RPC and once in the merge helper. The
  merge's writes carry no Context, so there is no per-slot check and no slot-map record. `[CERT]`
  `[ev: corpus B1490 §1490.4]`
  `[ev: organized/schedule/schedule-ux/vineflower/com/tridium/schedule/ux/rpc/BScheduleRpc.java:54-196]`
  `[ev: organized/schedule/schedule-ux/vineflower/com/tridium/schedule/ux/rpc/BScheduleRpc.java:242-251]`
  `[ev: organized/schedule/schedule-rt/vineflower/com/tridium/schedule/ScheduleUtil.java:234]`
  `[ev: organized/baja/baja/vineflower/com/tridium/sys/schema/ComplexSlotMap.java:656-668]`
- **Audit.** The helper writes its own `Changed`, `Added`, `Removed`, `Renamed` and `Reordered` records, and only when
  the Context has a user name; with none, the merge still runs and writes nothing. `[CERT]`
  `[ev: corpus B1490 §1490.3.3]`
  `[ev: organized/schedule/schedule-rt/vineflower/com/tridium/schedule/ScheduleUtil.java:208]`
- **Validation: none.** The date and date-range rules (`Start Cannot Be After End`, `Invalid Date`) run in a separate
  RPC, the Workbench field editor and the Hx events table; `save` accepts a range that ends before it starts and
  31 February. Overlap is a browser check. The validator interface the save iterates has no implementor in the
  corpus, so that call validates nothing in a stock station. `[CERT]` `[ev: corpus B1490 §1490.5.2]`
  `[ev: organized/schedule/schedule-rt/vineflower/com/tridium/schedule/ScheduleUtil.java:355-362]`
- **A failed merge reports success.** An exception inside the merge is caught, the stack trace goes to standard
  output, `copyFrom` runs, and the caller sees success; what was merged before the exception stays, and the
  fallback writes no audit record. `[CERT]` `[ev: corpus B1490 §1490.3.3]`
  `[ev: organized/schedule/schedule-rt/vineflower/com/tridium/schedule/ScheduleUtil.java:200-203]`
- **Concurrency: last writer wins.** No version token, no lock, no change notice in the open editor. A second save
  removes what the first added since the second's read and reverts what the first changed. The Workbench save runs
  the same merge. `[CERT]` for the missing token, lock and notice, `[INFER]` for the outcome of two overlapping saves
  `[ev: corpus B1490 §1490.6]`
  A run on a 4.14.0.162 lab station: a save built from an older snapshot reverted another user's saved edit, the call
  returned ok, and the audit shows an ordinary `Changed` row `[CERT-live]`.
  `[ev: sources/probes/B1490-html5-scheduler/live-2026-11-30.md]`
- **Durability: the live component only.** `save` calls no station save. The auto-save loop wakes every 60 s and saves
  when more than the frequency has passed since the last attempt; the frequency defaults to one hour, so an edit can
  wait more than an hour in memory, and a power cut or a restore from a backup in that window loses it `[INFER]` for
  that consequence. `[CERT]` `[ev: corpus B1490 §1490.5.1]`
  `[ev: organized/baja/baja/vineflower/com/tridium/sys/station/StationManager.java:28-41]`
  `[ev: organized/platform/platform-rt/vineflower/com/tridium/platform/BSystemPlatformService.java:385-390]`
- **An imported schedule opens read-only and `save` does not read that.** The editor's `readonly` answer is the
  parent slot read-only, or no operator write on the schedule, or an `ext` child (an imported schedule); `save` checks
  only operator write. `[CERT]` `[ev: corpus B1490 §1490.4]`
  `[ev: organized/schedule/schedule-rt/vineflower/com/tridium/schedule/BScheduleSnapshotHandler.java:157-166]`
- **A role with write only on the `specialEvents` child.** The help says the Workbench and HTML5 editors are the same
  except copy and paste `[CERT-doc]`. For this role it is false for the HTML5 editor: it opens read-only on every tab
  (the answer above looks at the schedule, not the child) and a direct `save` is refused. The Workbench keeps the
  Special Events tab writable. `[CERT]` `[ev: corpus B1490 §1490.4.2]`
  `[ev: Scheduling/AboutConfiguringWeeklySchedules-CE3E414D.txt:11]`

Nobody ran a second client against a role of that kind (B1490-G1), so this is read from code, not seen.

## 3 · Rules for a schedule write

1. **Read the stored shape, not the picture.** A weekly schedule keeps ranges as `schedule:TimeSchedule` children of
   `schedule/week/<weekday>/day`, each with `start`, `finish` and a dynamic `effectiveValue`; special events are
   `schedule:DailySchedule` children of `schedule/specialEvents`, and **slot order is priority**. `[CERT-doc]`
   `[ev: corpus B1490 §1490.7.2]`
2. **Always send `effectiveValue`.** A time range without one is ignored by the station (a lab run on 4.15.6.20:
   `out` did not change). `[CERT-doc]` `[ev: corpus B1490 §1490.7.2]`
3. **Compare `lastModified` just before you write.** Read the **live** slot, not a second snapshot: a `getSnapshot`
   copy carries `lastModified` set to now, so two snapshots always differ `[CERT-live]`. Abort when it differs
   from the value your edit started from, and with `save` send a copy built from that fresh read. This narrows the
   window and does not close it: nothing on the station joins the check and the write `[INFER]`.
   `[ev: corpus B1490 §1490.6.3]`
   `[ev: sources/probes/B1490-html5-scheduler/live-2026-11-30.md]`
4. **Prefer the narrowest write that does the job.** One day or one event by a component set loses at most that day
   to a racing writer; the whole-tree `save` can lose every change made since your read. Use `save` only when the
   whole schedule is meant to be replaced. For a `save`, the account needs operator write on the schedule and nothing
   else; for per-slot writes of the weekly ranges it needs admin write `[INFER]`. `[ev: corpus B1490 §1490.7.2]`
5. **Do not write an imported schedule.** The editor's read-only state is advice to the widget; the master overwrites
   a local edit at its next change or pull `[INFER]`. Edit it on its master. `[ev: corpus B1490 §1490.6.3]`
6. **Mind `cleanupExpiredEvents`.** It defaults to true, and the `execute` that follows a save removes a date or
   date-range event whose end has passed, with no audit record: an event saved with a past end can vanish a moment
   after the call returns `[CERT]` for the code path, the timing `[INFER]`.
   `[ev: corpus B1490 §1490.3.4]`
   `[ev: organized/schedule/schedule-rt/vineflower/javax/baja/schedule/BControlSchedule.java:205-212]`
7. **Mind the 4.15 values.** Week-of-month values 13 to 15 (`7 Days Before Last 7 / 14 / 21`) exist from 4.15; a
   4.14.0.162 schedule cannot hold values above 12, and an export of a schedule that uses them to a station older
   than 4.15.5 is refused (§ 4). `[ev: corpus B1490 §1490.8]`
8. **Save the station, then read it back.** Call the station save after the batch; auto-save waits up to an hour.
   Then re-read the schedule: the stored structure equals what you sent (the events in the order you sent), nothing
   else changed, `lastModified` moved, and `out`, `nextTime` and `nextValue` follow from an asynchronous `execute`,
   so read them again after a moment. `[ev: corpus B1490 §1490.7.3]`

## 4 · What 4.15.6.20 changes

By `javap -c` comparison with 4.14.0.162 (no decompiled 4.15 corpus), not by source: `[CERT]` for the compared
bytecode, `[INFER]` for the classes around it. `[ev: corpus B1490 §1490.8]`

- The classes of the save path are **identical**: the RPC, the snapshot handler, the dispatcher, the control and weekly
  schedule classes and the Workbench and Hx views. The permission checks, the merge, the audit records, the missing
  validation, the missing token and the missing change notice carry over.
- Week-of-month gains the values 13 to 15 (`getMax` 12 to 15), and `ScheduleUtil` gains an export gate: a schedule
  holding such a value is refused for a remote station older than **4.15.5**.
- The merge does not remove a child flagged `METADATA`; `copyFrom` (the import copy and the failed-merge fallback)
  uses `CompUtil.setOrAdd`.
- The browser JS differs in three files; the save path files (`ssc.js`, `Scheduler.js`, `WeekEditor.js`) are unchanged.
- The `ComplexSlotMap` and `SetOp` lines of the component-set column are 4.14.0.162 only: no 4.15 comparison was run.

## 5 · What was not run

Block 1490 lists twelve open gaps, B1490-G1 to B1490-G12 (G1 to G12); none of them is closed except part of G2.
`[ev: corpus B1490 §1490.7.3]`

- **B1490-G1** a role with write only on `specialEvents`, in the HTML5 editor and the Workbench: not run.
- **B1490-G2** two browser sessions saving: one case run (above), the audit of the others and the master-and-
  subordinate case not run.
- **B1490-G3** a direct `save` on an imported schedule, and whether the master overwrites it: not run.
- **B1490-G4** what can throw inside the merge and fall back to `copyFrom`: not read.
- **B1490-G5** the audit records of a browser `save` against a component set of the same change: not run.
- **B1490-G6** whether the shared editor classes (`TabbedCompositeEditor`, `DepthSubscriber`) refresh on a change:
  not read.
- **B1490-G7** which types the two RPC methods that take a client BSON value can make the station instantiate: not
  traced.
- **B1490-G8** how a browser reaches the view from a plain URL, and whether a station serves the Hx views by default:
  not traced.
- **B1490-G9** the effect of `CompUtil.setOrAdd` and which slot carries `METADATA` in 4.15: not read.
- **B1490-G10** a 4.15.6.20 export of `7 Days Before Last 7` to a 4.14.0.162 station: the fault text not seen.
- **B1490-G11** two saves started together: whether they interleave, and the final tree, not run.
- **B1490-G12** durability: a save, a kill before the auto-save, a restart; and the auto-save frequency of a JACE-8000
  and a Supervisor, not run.

Out of scope: any lint or tool change, and the recomputation of a trigger schedule on edit.

**See also:** `types/security.md` § 2.7 and § 2.8 (an RPC that applies a client copy: token, validator, read-only,
Context), `types/dashboard.md` § Write path (a station save after every write).
