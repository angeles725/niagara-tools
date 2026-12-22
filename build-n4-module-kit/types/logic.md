# Type: pure logic (rt control) (control core proven on ModuleA, 2026-08-31)

A control module: `BComponent`s with real control logic, no UI. Exemplar to READ before building: ModuleA-rt (`BRoom`, `BEvaporatorUnit`, `BDefrostController`). Start-here reading for rt: **`corpus-index.md`** → B744 (what an RT block is) + B737 (composition) + B730/B729 (idioms/timers), all P0.

Seed pointers for the surface not yet proven; the sections below are proven from the ModuleA-rt build:

- **Control engine — which thread runs what:** `execute()` and `atSteadyState()` run on the engine thread (`Nre:Engine`: one thread serves every timer callback and every queued `ASYNC` action, `com/tridium/sys/engine/EngineManager.java:558-578`); `changed()` runs on the thread that set the slot.
  An ordinary action and a link run "on the callers thread synchronously"
  (`niagara-help/devguide-clean/execution.txt:44`); a link sets its target on the thread that set the source slot,
  with a null Context (`com/tridium/sys/engine/SlotKnobs.java:31-46`,
  `com/tridium/sys/schema/ComponentSlotMap.java:705-711`, `javax/baja/sys/BLink.java:719-760`); the engine thread is
  kept for "timer callbacks and async actions" (`execution.txt:46`). So `changed()` runs on `Nre:Engine` when a timer
  or an `ASYNC` action set the slot, on a Fox circuit thread for a Workbench property edit, on the driver's thread for
  a proxy point a driver updated `[INFER]`, and on the source slot's thread for a link. One component's `changed()`
  can therefore run on several threads at once: fields shared by `changed()` and a timer action need their own
  protection, and a slow `changed()` blocks whichever thread set the slot. Guard every callback so it never throws.
  The thread names are not confirmed live (gap B1470-G3). `[ev: corpus B1470 §1470.4]` `[ev: corpus B1474 §1474.7]`
  Study the Control Engine in corpus (`corpus-nav show 6`) + kitControl (`BTstat` hysteresis: `sp ± diff/2`, HOLD
  between = deadband). `differential` is a band in degrees.
- **Engine-thread cost — HogsPage diagnostic:** visit `/spy/sysManagers/engineManager/hogs` (the `$HogsPage`, a child page `hogs` of the engine manager, registered at `com/tridium/sys/engine/EngineManager.java:441`; live check 2026-11-30, lab station 4.14.0.162: the path `sysManagers/engineManager/hogs` answered HTTP 200 with the table "Engine Hogs"; the old query-string form was not tried and is not used in the guides) to see the top engine-thread consumers; the jstack thread to trace is `"Nre:Engine"` (vineflower baja 4.14.0.162 `com/tridium/sys/engine/EngineManager.java:560`). Five-tier severity: `< 10 ms` OK · `10–50 ms` attention · `50–200 ms` move work to a driver worker · `200–1000 ms` critical · `> 1000 ms` probable blocking I/O. `$HogsPage` resets on station restart — collect while the station is live. The page builds an array of every component and sorts all of them before it prints 100, so do not open it in a loop on a large station. `[ev: corpus B31 §31.1.5]` `[ev: corpus B1484 §1484.7]`
- **Links, not polling:** inputs arrive via Niagara links; read input `BStatus` and fail safe on invalid/null. Empirical polling limits (N4 decompilation + B15; not Tridium-published): 1–2 k points @1 s safe; 5 k @5 s safe; 5 k @1 s marginal; above 5 k @1 s engine overload risk accumulates `[INFER]`. `[ev: corpus B15]`
- **Slots:** computed outputs = `TRANSIENT|SUMMARY|READONLY`; config = `SUMMARY|OPERATOR`. Same facet/BDouble rules as METHODOLOGY.md.
- **No servlet, no `-ux`** unless paired with a dashboard (then also read types/dashboard.md).
- **A control `BComponent`'s station MOUNT/ORD is integrator-placed config, NOT derivable from module source:** a `BComponent` does not live at a fixed path by default — the path (`Programacion/CompresorControl`) is what the integrator chose at commissioning. Do not fabricate a plausible path; state it is unknown and get it from a live oBIX nav or the operator. [ev: external retro niagara-research/retros/2026-09-04-dashboardpan-2d-to-3d-port-multi-session-coordination-retro Δ4]

## Safety fail-modes & timers
- **The 8 timer defense-in-depth layers (index — most already below; each stated once):** (1) anchor a free-running interval to a persistent `BAbsTime`, not `atSteadyState` [see "Anchor a free-running interval…"]; (2) arm in BOTH `started()`+`atSteadyState()` `[ev: corpus B729]`; (3) floor every delay `> 0` before `Clock.schedule`/`schedulePeriodically` [see "Guard any Clock.schedule…"] `[ev: corpus B801]`; (4) an INDEPENDENT liveness monitor on the producer's `lastTick` (stall > 3× period → fault + alarm) — the layer Tridium does NOT ship, author design `[ev: corpus B812]` (INFER); (5) ONE shared cancel path at both command edges + mode enter/exit, not only `stopped()` [see "Cancel EVERY actuation ticket…"]; (6) cancel every ticket in `stopped()` `[ev: corpus B775]`; (7) a manual run-now action + surfaced/safe-defaulted preconditions + a seeded first fire [see "A time-gated auto control needs THREE things…"]; (8) exemplar to copy — the `BAbstractAlarmMonitor`/`BTimeTrigger` self-heal `[ev: corpus B775 §775.6]`.
- folded as code: toolbelt/lint-delays.sh — layer 2-3 floor check is statically lintable; exit 1 on any ≤ 0 delay expression. `[ev: corpus B801]`
  Not documented by Tridium (`lint-delays`): the developer guide's timer paragraph names `Clock.schedule*` and states
  no delay floor; the `> 0` rule is measured (B801).
- **`lint-delays` reads every `BRelTime` literal factory and multi-line calls:** `BRelTime.make(ms)` and `makeSeconds`/`makeMinutes`/`makeHours`/`makeDays(N)` are recognized both as a delay argument and as a `BFacets.MIN` facet value, and a `Clock.schedule*(` call split over several lines is read to its closing paren. Never rewrite an equivalent facet (`makeMinutes(1)` → `makeSeconds(60)`) or collapse a call onto one line to satisfy the lint — a parser gap is a lint bug to fix in the kit. `[ev: retro panccadia-restart-seq-comp-lockout-hours Δ1]`
- **Keep the delay floor INLINE in the `Clock.schedule` argument, or within 50 lines of its variable binding:** `lint-delays.sh` reads an inline `BRelTime.make(Math.max(x, k))` floor directly; for `BRelTime.make(v)` it traces the binding of `v` up to 50 lines back (a `Math.max` floor, a `BRelTime` literal or a floored static helper) and FAILs `unfloored` when it finds none (`toolbelt/lint-delays.sh` header). The one-liner `Clock.schedule(Math.max(delayMs, MIN_DELAY_MS))` stays the clearest form. T7 hit the earlier lint, which FAILed a variable floor; tracing the binding is the current rule. `[ev: retro apillm-headless-servlet-rt-4.14-deltas Δ6]`
- **GC-induced engine timer drift warning:** Niagara ships with ParallelGC (JDK 8 default); a Full GC stop-the-world pause (100–500 ms on the default 1 GB heap, 500 ms–2 s on a 4 GB heap) stops the engine thread and can skip a timer callback entirely — timer periods < 1 s are at risk. For safety-critical timing, add to `nre.properties`: `-XX:+UseG1GC -XX:MaxGCPauseMillis=200` (the medium-station setting of §31.3.5; a soft target — Full GC can still exceed it; G1GC reduces the risk but does not eliminate it). `[ev: corpus B31 §31.3.1, §31.3.5, §31.3.8]`
- **Anchor a free-running interval to a persistent clock, not to `atSteadyState`:** hold the last event time in a `HIDDEN` `BAbsTime` slot (`defaultValue = BAbsTime.NULL`, NOT transient); on re-arm compute `elapsed = Clock.millis() - getLastEventTime().getMillis()` and schedule `max(interval - elapsed, 0)` (`isNull()` → full interval). Rescheduling the full interval on every `atSteadyState` starves the timer across restarts. Clock/BAbsTime API [CERT] (`javax/baja/sys/Clock.java`, `BAbsTime.java`); the restart re-arm [INFER · pending station smoke-test] [ev: retro coldroompan-rt-hardening #2].
- **Anchoring is NOT enough — a self-armed timer MUST arm from `started()`, not only `atSteadyState()`:** `atSteadyState()` is a bootstrap-only callback (fires once, after the steady-state timeout); `started()` fires whenever the component's running state → true, INCLUDING a late mount onto an already-running station (commissioning). Arm in BOTH: `atSteadyState(){ if(isRunning()) arm(); }` + `started(){ super.started(); if(Sys.atSteadyState()) arm(); }` (+ optional `clockChanged(BRelTime){ arm(); }`). Verified canonical: the anti-pattern "override atSteadyState AND NOT started" has ZERO hits across the entire Tridium first-party corpus — Tridium NEVER arms a timer only in atSteadyState. A ModuleA `BDefrostController` armed only in `atSteadyState` never desescharcha when mounted late; CompPan `BCompressorControl` freezes lead/lag rotation + start-prove. [CERT · BComponent.java:333-341/380-384, BTimeTrigger.java:213/221/294] [ev: corpus B729, retro 2026-09-03-self-firing-timer-needs-started-not-only-atsteadystate.md]
- **Relative tickets ignore the wall clock; absolute ones follow it — and need `clockChanged`.** `Clock.schedule(…, BRelTime, …)` and `schedulePeriodically(…, BRelTime, …)` run independently of system-clock changes; `schedule(…, BAbsTime, …)` and the absolute-start `schedulePeriodically(target, BAbsTime start, period, …)` depend on it, and the javadoc requires the component to realign itself in `BComponent.clockChanged(BRelTime shift)` (devguide source 4.15.6.20 `baja/javax/baja/sys/Clock.java:152-156,176-181,228-239`; devguide `execution.txt:64-66`). A class that arms an absolute ticket overrides `clockChanged` to cancel and re-arm it (owed Go lint G24 `absolute-ticket-clock`). `clockChanged` is called only when the wall clock has stepped against the engine's tick counter by 1 s or more (an NTP or manual set; vineflower baja 4.14.0.162 `com/tridium/sys/engine/EngineManager.java:241-274`): a daylight-saving change or a time-zone rule change moves neither the epoch milliseconds nor the tick counter, so it never calls `clockChanged`, and only code that reads hour, minute and day fields feels it. Wall-clock work that must follow local time belongs to a `TriggerSchedule` (next bullet). `[ev: corpus B1482 §1482.1, §1482.2]` An override on a subclass of a history extension calls `super.clockChanged` first: the base `BIntervalHistoryExt` rebuilds its collection ticket from now there (history-rt vineflower 4.14.0.162 `javax/baja/history/ext/BIntervalHistoryExt.java:181-186`). The platform's own BACnet trend-log extensions differ between versions: in 4.14.0.162 the bodies of nine of them do not call `super`, so the interval ones do not re-arm their collection ticket; in 4.15.6.20 eight of the nine do (bytecode; the effect is `[INFER]`). `[ev: corpus B1482 §1482.4, §1482.9]` `[ev: retro devguide415-runtime-api-corrections Δ3]` `[ev: corpus B1304 §1304.2]`
- **Fixed wall-clock actions (N defrosts a day) belong to a `TriggerSchedule`, not a hand-armed `Clock` chain.** It holds one `Clock.schedule` ticket to the next trigger, recomputed on start, station start, `clockChanged` and edit; `nextTrigger` is OPERATOR|READONLY|SUMMARY and NOT transient, so it survives a restart (flags 265, vineflower schedule-rt 4.14.0.162 `BTriggerSchedule.java:102`; devguide source 4.15.6.20 `:274`), and the `triggerMissed` topic fires once when a recompute finds `now > nextTrigger + 1 s` (4.15.6.20 `:524-527`). Link `trigger` to an idempotent action, link `triggerMissed` to an explicit late-defrost policy, and keep `Clock.schedule` for relative delays. Recipe: `types/logic-authoring.md` § Schedule integration. `[ev: retro devguide415-r2-control-alarms-schedules Δ9]` `[ev: corpus B1335 rows 1-4]`
- `toolbelt/lint-timers.sh` WARNs the hand-armed shape as `wall-clock-timer` (a `Clock.schedule*` call whose time
  argument is a `BAbsTime` built in the same method, in a class with no `clockChanged` override) and, as a judgement
  call, a tick that does nothing but resolve an ORD as `tick-resolves-ord` (a `BOrd.make(` or `.resolve(` in the handler
  of an action a `Clock.schedule*` call names: use a link or a Subscriber, or resolve once in `started()`);
  `// timer-ok: <reason>` on the line above silences a row. The first row reads a `BAbsTime` from any source (built
  here, a field, a parameter) and is cleared only by a `clockChanged` that touches the same ticket field: an override
  that only logs does not clear it, `clockChanged` is not called for a daylight-saving change or a step under 1 s, and a
  periodic absolute ticket is never recomputed from now. Two judgement rows follow it, `wall-clock-age-purge` (a
  wall-clock age compared in a branch that removes persisted state) and `wall-elapsed` (a difference of two wall-clock
  reads kept as a period or compared with a number): use `Clock.ticks()` for an elapsed time. [CERT-doc]
  `niagara-help/devguide-clean/execution.txt:30,32,64-66` (timers and links as the execution flow);
  `niagara-help/bajadoc/javax/baja/sys/Clock.html:337` ("ticks are independent of changes to system time").
  `[ev: issue #1252]` `[ev: corpus B1482 §1482.2, §1482.5]`
- **Clock step and boot date: five items to answer for a component that reads the time** `[ev: issue #1288]`. Each names
  the check that backs it; the re-arm test recipe is `types/moduleTest.md` § Recipe — test a clock step.
  (a) **Elapsed time comes from `Clock.ticks()`; a wall read is for a stamp or a display.** `SlidingWindowDemandCalc`
  stores `long thisCountChangeTicks = Clock.millis()`, a wall-clock read under the name of a tick count, and takes a
  pulse period from the difference: a step forward of 1 h gives one 3600 s period read as a slow rate, a step back a
  negative period read as a fast rate (`BSlidingWindowDemandCalc.java:917-929`; the effect is `[INFER]`). Check:
  `lint-timers` `wall-elapsed`. `[ev: corpus B1482 §1482.5]` `[ev: code BSlidingWindowDemandCalc.java:917-929]`
  (b) **A deadline stored as wall time is re-checked at `started()` and capped before it becomes a timer.** A timed
  override stores its expiry as wall time and re-arms from it at `started()`; from a 1970 boot the difference is about
  56 years (`WritableSupport.java:75-94`, `:225-243`; the effect is `[INFER]`, gap B1482-G4). Check: design review.
  `[ev: corpus B1482 §1482.7]` `[ev: code WritableSupport.java:75-94]`
  (c) **Every absolute ticket is cancelled and re-armed in `clockChanged`, and the override is cheap and does not throw.**
  The engine calls it for a step of 1 s or more only, and a throwing override is logged SEVERE and swallowed
  (`EngineUtil.java:145-150`). Check: `lint-timers` `wall-clock-timer`, and the test recipe above.
  `[ev: code EngineUtil.java:145-150]` `[ev: corpus B1482 §1482.4]`
  (d) **A history extension of the module expects the drop of a step back and is not "fixed" by clearing it.** After a
  step back an interval history extension drops its records for the step plus half an interval, shows a fault with a
  text and recovers by itself (`BHistoryExt.java:726-746`). Check: design review. `[ev: corpus B1482 §1482.3]`
  (e) **A purge by age from a wall stamp is an operator action or a monotone count.** A wall-clock age that removes
  persisted state turns a boot with a wrong date into a purge. Check: `lint-timers` `wall-clock-age-purge`.
  `[ev: corpus B1482 §1482.5]` What the component does when the date is wrong at start is a design question too: a boot
  before NTP reads the wrong date, and every stamp it writes then is wrong until the clock is set.
- **A sensor-fault control posture is an operator config slot, not a baked constant:** expose hold-last / force-cool / force-off as a `SUMMARY|OPERATOR` slot defaulting to the current behavior, so hardening never silently changes control on a live plant. [ev: retro coldroompan-rt-hardening #4] **Carve-out:** "default to current behavior" applies to a change on an ALREADY-COMMISSIONED path only; a brand-NEW safety/startup slot has no operator setting to protect and must default to the SAFE posture (sentinel `0 = AUTO`) — safety wins, and you flag the behavior change in the retro + version note. [ev: retro soft-start-staggered-startup · L15]
- **Alarm-limit slots the control does not read are correct by design — alarms NOTIFY, they never STOP control:** do not wire `roomHighAlarmLimit` / `evapHighAlarmLimit` / … into the control decision; they belong to the facade/alarm source, not the control path. [ev: bitácora coldroompan-rt-hardening §4 row C]
- → **When an ML model proposes a setpoint or stage command, the same doctrine applies:** wrap the proposal in the PROPOSE-VALIDATE gate (range clamp, rate-of-change limit, anti-short-cycle, HOA-OFF lockout, fallback-on-NaN) before it reaches the control core. The model is an input to the control system, never a bypass of its protection layers. See `types/ml-libraries.md` for the full safety architecture and the library selection map.

- **A `Long.MIN_VALUE` "never happened" time sentinel MUST be guarded at EVERY subtraction site:** `now - Long.MIN_VALUE` overflows negative for any real `Clock.millis()`, so a `(now - sentinel) >= delay` gate is false forever and the rack NEVER stages a compressor — silent, catastrophic, and it compiles and passes the verify gate (caught only by a pre-compile reviewer). Guard `sentinel == Long.MIN_VALUE || (now - sentinel) >= delay`, or use `0` / an explicit DISABLED state instead of the extreme sentinel. [ev: retro comppan-fase1-staging · L1]
- **Cross-refs (folded into `METHODOLOGY.md`):** never retype a live slot — bog boot crash (§Schema/upgrade safety · S1); `0` on a protection limit means DISABLED not worst-case (§Domain correctness · L2).

- **Distinguish 'invalid reading' from 'bad value' — on a dead sensor assume the COMMANDED state, fault only on a VALID out-of-range reading:** `running[k] = ampsValid ? amps > thr : cmd[k]` — when you cannot measure, assume commanded; conclude "failed to start" (and latch a healthy unit out) ONLY on a valid low reading, or a dead amp sensor false-faults good equipment. [ev: retro comppan-fase1-staging · L3]
- **Latch a start/safety fault and require an operator `faultReset` slot; never auto-retry a failed rotating-equipment start:** auto-retrying a compressor that failed to start can damage the motor — expose a momentary `faultReset` (`SUMMARY|OPERATOR`, self-resetting); the unit stays out with alarm until the operator acknowledges. [ev: retro comppan-fase1-staging · L4]
- **Persist only state that must survive a restart; add `resetTransient()` called in `stopped()` so a disable→enable cold-starts:** persist run-hours (non-transient, seeded once at `atSteadyState` via a `hoursSeeded` flag) and keep commands/running/faults/timers transient — a disable→enable reuses the SAME instance (not a restart), so without the reset it resumes stale commands. [ev: retro comppan-fase1-staging · L7] The `hoursSeeded` guard is one instance of the general seed-before-first-execute pattern, and "non-transient" alone does not survive a crash restart — see § Restart & persistence below for both.
- **Arm the self-firing heartbeat tick in its OWN try/catch, BEFORE the first `execute()`:** if `armTick()` runs after `execute()` in one try and that first `execute()` throws, the tick is skipped and the control degrades to reactive-only forever. [ev: retro comppan-fase1-staging · L8]
- **Cancel EVERY actuation ticket on ONE shared cancel path, invoked at BOTH command edges and at mode enter/exit — not only in `stopped()`:** once a unit grows from one ticket to three (start / stop-run-on / defrost-fan-off), a stale run-on fire otherwise turns the fan off mid-cooling. [ev: retro coldroompan-fan-mode-defrost · L10]
- **Ship the whole mechanism with an unvalidated safety-critical data function STUBBED to NaN (provably inert), never invented placeholder numbers:** when a feature needs field data not yet validated (e.g. an R404A P-T curve), a NaN stub keeps the adapter on its fixed fallback so zero invented numbers reach the plant; activation later is a one-function fill-in. [ev: retro comppan-fase3-floating-suction · L13]

- **A time shown in a POLLED UI is a READONLY `BAbsTime` ANCHOR set at the event edge, never a stored `BRelTime` "remaining":** a `BRelTime` freezes between engine executions; store the event instant as a `TRANSIENT|SUMMARY|READONLY` `BAbsTime` and let the reader/SPA compute `now − anchor` each poll (the reader needs an AbsTime accessor — see `types/dashboard.md`). [ev: retro process-timers-and-defrost-audit · L16]
- **Reserve `Flags.HIDDEN` for engine timer callbacks; anything an operator / oBIX / HMI must invoke needs a NON-HIDDEN action:** a `@NiagaraAction(flags=HIDDEN)` shows an empty Workbench Actions menu and 0 `<op>` over oBIX — expose a public `forceDefrost` / `runNow` that calls the same routine. [ev: retro hidden-actions-not-invocable-and-runtime-anchor-verification · L17]
- **Guard any `Clock.schedule` reachable via a linked input with `if(!Sys.atSteadyState()) return;`, set the anchor/state slot BEFORE scheduling, and validate `period > 0` before `schedulePeriodically`:** a linked input propagating during `activateLinks` → `changed()` → `execute()` → `Clock.schedule` throws `NotRunningException` (the `isRunning()` guard does NOT cover it), and a throw after a null anchor leaves it null AND unarmed. [ev: retro self-firing-timer-needs-started-not-only-atsteadystate · L18]
- **A time-gated auto control needs THREE things or it silently "never enters": a manual run-now action, its enabling preconditions surfaced (or safe-defaulted), and an anchored/seeded first fire so a restart doesn't reset the countdown:** the defrost "never entered" was all three (`hasDefrost` default-false with no field, interval re-armed full on every restart with a null `lastDefrostTime`, no manual trigger) — design gaps, not sequence bugs. [ev: retro process-timers-and-defrost-audit · L20]

- **Cycle-anchor checklist — for any scheduled equipment cycle (defrost, purge, rotation), declare the anchors explicitly, in the design comment AND the code:** (1) is the DURATION timed from-actuation (the ticket arms when the output actually energizes) or from-request (armed before actuation, so any delay between request and actuation is silently counted against the duration)? (2) is the INTERVAL re-armed from-end (stamped when the cycle completes) or from-start (stamped when it begins, so a long-running cycle shortens the gap before the next one)? A `BDefrostController` that arms `durationTicket` in `beginDefrost()` (before `doDefrostFanOffExpired()` energizes the resistance) is duration-from-request; one that stamps `lastDefrostTime` in `doIntervalExpired()`/`requestDefrostCycle()` (at cycle START) is interval-from-start. Neither is automatically wrong, but an UNDECLARED anchor is: the customer's actual contract (duration-from-actuation, interval-from-end) can silently diverge from the code's anchor, and nothing surfaces the mismatch until a commissioning walkthrough compares wall-clock behavior against the spec. Stamp the persisted anchor at the CHOSEN moment (see "Anchor a free-running interval…" above for the persistence mechanics) and test restart behavior against the declared choice, not an assumed one. `[ev: retro panccadia-defrost-sequencing-hmi-reload-deltas Δ6]` `Source: ModuleA-rt as of 2026-09-23, BDefrostController doIntervalExpired() ~695 and beginDefrost() ~810, as the retro Evidence records. [ev: retro panccadia-defrost-sequencing-hmi-reload-deltas]`

- **Release-point gate — one rule for every place that RE-APPLIES outputs after a suppressed state (station restart, defrost/drip exit, mode exit):** (1) **never assume the prior output state** — a same-scan shortcut that asserts an output together with another "because it is already on" is correct in steady state and a live bug at power-on, since a restart always starts from OFF (and the power-on stagger forces outputs OFF); route every such assert site through ONE pure gate keyed on an explicit flag (e.g. `restartSequencing`); (2) **a gate fixed for ONE release point is not automatically open at the others** — when a timing gate is added for the restart, audit EVERY caller of the guarded apply methods (defrost exit, drip exit, mode change) and decide per caller; (3) **branch on the output's state BEFORE release, not only on "was this release point suppressed"** — an output that stayed asserted through the suppressed state (an air-defrost fan never stops; an electric-defrost fan does) needs no hold or ramp, and gating it anyway produces a needless stop/restart cycle (motor wear). Pass the caller-supplied facts (`airDefrost`, `fromDrip`) into the pure gate and pin the per-caller order with source-structural tests. `toolbelt/lint-timers.sh` reports rule (2) as an advisory `release-gate-parity` WARN: a release point (`exit*`/`end*`/`finish*`/`leave*`/`on*Exit|Expired|End`) calling an `apply*()` that `started()`/`atSteadyState()` re-applies behind a `begin*()` gate, without calling that gate. [ev: retro panccadia-restart-seq-comp-lockout-hours Δ8] [ev: retro continuous-fan-post-defrost-delay Δ2] [ev: retro continuous-fan-post-defrost-delay Δ3]
- **A release/unblock predicate must OBSERVE that a gate fired, never INFER it from configured durations:** a predicate that reconstructs "this unit's release was already held off during window W" from a config comparison (`startDelay <= windowDelay`) silently assumes the triggering event rises at the start of W — a late-rising event inside W breaks it and releases the output early. Set a TRANSIENT flag at the exact moment the gate blocks, consume it in the predicate, and clear it on the shared cancel path. Rule: whenever a decision depends on "did X already happen during W", record X when it happens. [ev: retro panccadia-restart-seq-comp-lockout-hours Δ9]
- **An AUTOMATIC lockout on a sustained proof-of-run fault is opt-in and AUTO-only — the inverse of HOA-OFF dominance:** (a) default it OFF/disabled (feedback sensors have proven unreliable in the field); (b) act ONLY on a unit in AUTO and NEVER override a manual HAND/ON — gate the request on the mode, not merely "not OFF"; (c) reuse the module's EXISTING OFF state rather than inventing a new one, so staging/UI/alarms need no new-state plumbing; (d) reset the fault-duration timer on EVERY step the unit is not in AUTO (not only when the fault clears), so a return to AUTO always starts a fresh full window, never an immediate re-trip. The automatic action leaves a latched, operator-cleared trace distinct from a manual OFF (`METHODOLOGY.md` § Domain correctness). Cross-link: HOA OFF lockout dominance, § Zero-demand / idle state item 5. [ev: retro panccadia-restart-seq-comp-lockout-hours Δ7]
- **Check the inrush before the over-current lockout is enabled:** the delay of an automatic over-current lockout
  must be longer than the unit's start inrush, or a healthy start trips it. A 2 s default is shorter than a typical
  compressor inrush (an operator set 5 s after the first warning). The module docs name the inrush check as a
  commissioning step: read the current across a real start, set the delay above it, and only then enable the lockout.
  `[ev: issue #867]` (retro R1 ΔB3)
- **Changing what makes a persisted wear counter accrue is a ROTATION-LIVENESS change, not a metering change:** moving run-hour integration from "commanded" to "proven running" means a unit that never starts accrues zero hours and stays PINNED first in a least-hours rotation — commanded again and again while the rack runs one unit short. Any change to the predicate that drives a wear-based rotation/staging metric ships with (a) a rotation-consequence test (a no-start unit behaves as designed), and (b) the concrete regression test that least-hours rotation SKIPS a unit with an active proof fault (or that a rotation shipped without the opt-in auto-lockout forced on is flagged) — plus the consequence named in the feature's deploy checklist. Operator vigilance is not the escape hatch. [ev: retro comppan-fase2-amps-alarms Δ6] [ev: retro panccadia-commissioning-lessons Δ13]

### Operator-entered bounds: handle `min > max` explicitly `[ev: retro n4-course-handson-slotomatic-authoring Δ4]`
A component whose operator enters both bounds must decide what a swapped pair means. The course exam's `BLimiter`
clamps with `if (in < min) out = min; else if (in > max) out = max; else out = in`
(`sources/n4-dev-course/solutions/cert-exam/…/BLimiter.java:165-176`). Entered live as Max=25, Min=75 (`[ev: live 2026-10-16 BLimiter Max=25
Min=75]`), it gives `out = 75` for every `in < 75` and `out = 25` for every other `in`, and never passes `in`
through. Nothing in the status shows it. Remedy `[INFER]`: the exam accepted the unguarded code. Either set the
output to fault (§ Tridium rt idioms, "Degrade honestly") while `min > max`, or refuse the edit. A validator only
refuses edits from a user, not link-fed values (§ Tridium rt idioms, "A validator does not guard link-fed values"),
so a linked bound still needs the fault path. The same `BLimiter` puts `if (!isRunning()) return;` first and
dispatches on `in`, `min` and `max` only (`:154-159`), which is the callback contract in § Tridium rt idioms.

## Restart & persistence

"Non-TRANSIENT" and "survives a restart" are NOT the same guarantee: a non-TRANSIENT slot reaches disk only when the station is SAVED (`config.bog`). The platform auto-save is periodic and coarse (as long as 24 h on a controller), so a watchdog crash/restart with no save in between loses every change since the last save — an accumulated wear counter dropped from tens of hours to single digits this way. Pick the mechanism by the kind of state:

| State | Mechanism | Restore rule |
|---|---|---|
| Operator config (setpoints, HOA/modes, enables) | debounced station save on change | the `.bog` value; a file backup restores by REVISION (recency), never by max |
| Monotonic accumulator (run hours, cycle counts) | file-backed backup on a coarse tick + state-change edges | `max(slot, file)` — a stale or corrupt file never wins |
| Commands, running state, faults, timers | none — keep TRANSIENT, reset in `stopped()` | cold start |

- **Operator writes must reach `config.bog` — request a DEBOUNCED station save; never rely on the platform auto-save:** on any `OPERATOR`, non-`TRANSIENT` property change of a running component at steady state, request `Sys.getStation().save()` through a pure policy (`ConfigSavePolicy`: is this property an operator, persisted config slot? is the component running and at steady state?) plus ONE pending save ticket (`ConfigSaveScheduler`: a burst of writes re-arms or coalesces into a single save, never one save per write). Exclude accumulators and computed outputs — those are checkpointed on their own cadence (see `types/issues-and-gotchas.md` §I2), and saving on every cycle is the hot-write flood. [ev: retro panccadia-persistent-config-hoa Δ2] `[ev: corpus B402]`
- **The debounced save is per STATION, not per component: one operator change yields at most ONE station save,
  however many modules observe it.** A station has one `config.bog` and a save writes all of it; a debounce only
  coalesces what goes through the same instance, so "one ticket" per owner is N saves per change (a control module
  and its dashboard module each requested a save for the same change, and five of seven operator changes wrote
  `config.bog` twice, 2 s apart: duplicated flash wear on a controller and a second save for no gain). The
  mechanism, in this order: `[ev: retro double-station-save Δ1]`
  1. **The component that OWNS the persisted slot requests the save.** It holds the one `ConfigSaveScheduler` and
     the module's one `Sys.getStation().save()` call site.
  2. **A module that only forwards or mirrors an operator write requests none for that write.** A dashboard facade
     whose slot is linked into the control slot is such a module (`types/dashboard.md` § Facade contract &
     commissioning links).
  3. **Where two owners can both fire for one change, the ticket skips its save when a station save STARTED after
     the change it covers.** The ticket compares the time of its last covered change against the time the last
     station save started and saves unless that start is strictly later. It fails toward saving: equal stamps, an
     unknown save time and a clock that stepped back all save. The start time is station-wide, so it must be read
     from the station and never from a field of the module: the save runs as a `StationSaveJob*` child of
     `Services/JobService` that carries `startTime` and `jobState`, and a save requested while one is running
     returns without saving, so a ticket that fires during a save it is not covered by re-arms instead of calling
     `save()`. `[ev: corpus B1176 §1176.1]` `[ev: corpus B1191 §1191.1]` No job after a restart means "unknown":
     save.
- **Do not write a scheduler: copy the kit's ONE reference and its test.** `ConfigSaveScheduler` (with
  `ConfigSaveDecision`) is a Baja-free class in
  `fixtures/MinimalPan/MinimalPan/MinimalPan-rt/src/com/angeles/MinimalPan/model/`, with the pure policy test
  `ConfigSaveSchedulerTest` beside the fixture's other pure test (`toolbelt/run-pure-test.sh <Module>-rt
  <pkg>.model.ConfigSaveSchedulerTest`): a burst is one save; two owners and one change are one save; a later
  change still saves; a change during a running save is saved after it; equal or backward stamps never lose a
  save. `scaffold-module.sh --type logic` copies both into a new control module; the dashboard fixture ships
  none, by rule 2. The class comment shows the adapter wiring (the ticket, `Clock.millis()`, the one `save()`
  call, the save-job read); the adapter is Baja code, so pin its order with a source-structural test. A module
  that already carries its own copy replaces it with the reference when it is next touched for persistence, in
  place (an existing module is fixed in place, never restructured: `METHODOLOGY.md`). Checklist line for any
  module that persists operator config: "one save requester, the slot owner; reference scheduler with its test;
  `station-save` row read; one `Saved` line per change in the station log". `verify-module.sh --src` prints the
  `station-save` row (the classes that call `Sys.getStation().save()`, each at file:line: none or one PASS, two
  or more WARN) and `BUILD-LOOP.md` § 6.b item 10 is the live check. `[ev: retro double-station-save Δ2]` `[ev: retro double-station-save Δ3]`
- **A persisted accumulator survives a CRASH restart only through a file-backed backup:** back it up via `BIFile`/`BFileSpace` at `file:^<module>/<instance>-<name>.json` (`file:^` resolves to `<station>/shared/`); no `module-permissions.xml` change is needed — `BajaFileUtil`/`BIFile`/`BFileSpace` wrap the sensitive operations in `AccessController.doPrivileged` and the default grant set covers them. Write on a coarse periodic ticket PLUS the state-change edges (never every scan); seed by max-merging the file against the live slot (`hours = max(slot, file)`), so a missing/corrupt file never loses data and a stale file never wins. Max-merge is valid ONLY for a monotonic accumulator — never copy it into an operator-config backup (next bullets). [ev: retro panccadia-restart-seq-comp-lockout-hours Δ5] `[ev: corpus B289]` `[ev: corpus B38 §38.4.2]` `[ev: corpus B635]`
- **Atomic file replace must be Windows-safe — a three-candidate `dest`/`.bak`/`.tmp` protocol, never "delete dest, then move tmp":** `BFileSpace.move()` is backed by `File.renameTo()`, which overwrites an existing destination on POSIX but REFUSES (returns false / throws) on Windows; deleting `dest` before the move leaves a window with ZERO valid copies if the station dies in between. Protocol: write `.tmp` and sync it to storage before any rename (the station's own save writes `.working`, syncs, then renames; `BPlatformService.powerSafeSave` does the same, `BPlatformService.java:211-225`); clear a STALE `.bak` (Windows also refuses an existing `.bak` destination); rename `dest` → `.bak`; move `.tmp` → `dest`; best-effort delete `.bak` only after a successful move; on a failed move, best-effort restore `.bak` → `dest` and KEEP `.tmp` (never delete on failure). Every reader considers all three candidates, never only the resolved `dest`. Test fakes for this protocol model Windows rename-refuses-existing-destination semantics — a POSIX-overwrite fake gives false confidence. [ev: retro panccadia-restart-seq-comp-lockout-hours Δ6] `[ev: corpus B1487 §1487.4.1]`
- **`toolbelt/lint-power-safe-write.sh <src-root>` WARNs a write that skips that protocol:** `new FileOutputStream(`,
  `new FileWriter(`, `Files.write*(`, `Files.newOutputStream(` or the `getOutputStream()` of a `BIFile`, in a class that
  names a station-file anchor (`file:^`, `^^`, `getStationHome`, `BIFile`, `BFileSpace`), with no temp file, no sync
  (`getFD().sync()`, `FileChannel.force`) or no move in the class; the row names the missing steps. A power cut during an
  in-place write leaves a half-written file, the old copy is gone once the stream is open, and no recovery service
  records a module file. A `persistence:` line in the module map (`types/structure.md` § Module map) or
  `// power-safe-ok: <reason>` on the line above the write silences it. `[ev: issue #1324]` `[ev: corpus B1487 §1487.3]`
- **Operator-config backups are NOT monotonic — restore by RECENCY with an explicit revision, never "any valid candidate" or a max-merge:** every backup record carries a `revision`; the restore picks the valid candidate with the highest revision, candidate order `dest` > `.tmp` > `.bak` as the tie-break. Implement the choice as a pure helper (`selectForRestore(candidates) → candidate`) with JUnit over every candidate combination; a max-merge copied from an hours-style backup silently resurrects an OLDER, larger setpoint. Checklist line for any config backup: "restore rule = revision/recency, pure selector tested". [ev: retro comppan-pressure-staging Δ2]
- **A revision-gated restore needs FOUR proofs before deploy:** (1) the revision is loaded from the backup BEFORE any `execute()` can write it; (2) it increments only on ACCEPTED changes — never on boot, on an idle step, or on a rejected write; (3) every persisted field (e.g. rotation state, not only the setpoints) bumps the revision or carries its own recency; (4) only last-VALID values are backed up (an out-of-range or rejected value never reaches the file). Each proof is a named test or a source-structural pin. [ev: retro comppan-pressure-staging Δ3]
- **Seed from the persisted slot BEFORE the first `execute()` — and before the first restart that relies on it:** the pure model is recreated on every start; the adapter re-seeds it from the persisted slots (and the file backup, per the rules above), a one-shot guard applies (`hoursSeeded`-style), and only THEN may `execute()` mirror state back to the slots — a mirror that runs first writes the model's fresh defaults over the persisted values. The same pattern covers every persisted model field (run hours, an automatic-lockout latch, revisions); author it once per module as a named seed step, and pin the ORDER with a source-structural test (the seed call precedes the first mirror in `started()`/`atSteadyState()`), because the baja-offline boundary blocks a behavioral adapter test. On the FIRST deploy of a new persistence/backup mechanism no backup exists yet: seed it from the current live values (or document the one-time reset as accepted) BEFORE the station restarts, and re-read the persisted operator state (HOA modes, setpoints, run hours) after that restart — a wear counter that drives rotation otherwise silently restarts from zero. [ev: retro comppan-auto-lock-indicator Δ4] [ev: retro panccadia-commissioning-lessons Δ5] [ev: retro station-backup-before-deploy Δ3] (The matching commissioning-checklist row in `BUILD-LOOP.md` §6.b is owed; see the kit `open_issues` in `toolbelt/kit-state.sh build-state`.)

- **Where each kind of state lives, and what the online backup skips.** `[ev: corpus B1462 §1462.1]`

  | State | Store | Online backup |
  |---|---|---|
  | Component config, non-transient properties, links | `config.bog` in `file:^^`, as of the last save | yes |
  | Trends, a module's own record stream | a history (`.hdb` in `file:^^history`) | **no** |
  | Alarms | `alarm.adb` in `file:^^alarm` | **no** |
  | Slot writes and action invocations made with a user Context | `AuditHistory` (500 records, roll) | no |
  | Module files (backups, exports, reports) | `file:^<module>/` (`Sys.getStationHome()`) | yes, unless the name matches an exclude |

  The default excludes are `*.hdb;*.adb;*.lock;*backup*;console.*;config.bog.b*;config_backup*`
  (`BBackupService.java:149-152`, `backup-BackupService.txt:114`): **never name a module file `*backup*`** — an
  accumulator backup called `run-backup.json` is left out of every `.dist`: the filter is a whole-name glob where `*`
  matches any run of characters (`BBackupService.java:129-158`, name test `:1002-1008`; `PatternFilter.java:56-99`),
  and only whether the match ignores case is [INFER] (not read). `[ev: corpus B1486 §1486.2]`
  Name it `<instance>-<name>.json` as above; the five questions of a restore are in `types/logic-authoring.md`
  § A module that keeps data must survive a restore, and `toolbelt/lint-backup-excluded-names.sh` reads the
  names. A history or alarm a client must keep is exported, not backed up.
- **A JACE auto-saves once a DAY and keeps NO backup by default.** Base `BSystemPlatformService`: HOUR and 3 backups
  (`BSystemPlatformService.java:116`); the QNX subclass and the J8 startup guide: "every 24 hours for any embedded
  JACE", "Versions to Keep — Default is 0" (`J8ReviewingadjustingPlatformServicesP-A88B80EC.txt:39-45`). That is
  why the debounced save above exists. `[ev: corpus B1462 §1462.2]` `[ev: corpus B402]`
- **On a battery-less JACE the DataRecoveryService is the only thing between a change and the next save.** It
  records changes in SRAM, flushes them to `dataRecovery/*.drdb`, replays them at boot and forces a station save
  near its capacity (code: 75 %, `BDataRecoveryService.java:796`). When more saves than the limit are asked
  for (code default 3 saves in 15 min, `:228,231`) it raises the station fault `dataRecoverySave` and the service
  status stays `Ready`, so look at the station faults, not the status (`:2370-2387`; 4.14.0.162). A service that is
  itself in status `fault` (station fault `dataRecoveryFault`) is the case that replays nothing: the station logs
  "DataRecoveryService in fault, could not restore recovery data" and boots from the last save
  (`organized/baja/baja/vineflower/com/tridium/sys/station/Station.java:271-277`). So keep the debounce window well
  above 5 min on a controller, and never save per change. `[ev: corpus B1410]` `[ev: corpus B1462 §1462.2]`
  `[ev: corpus B1487 §1487.2]` `[ev: corpus B1487 §1487.2.4]`
- **Flag a high-churn, rebuildable slot Non-Critical (`Flags.NON_CRITICAL`, `N`, 4.10+), never a setpoint.**
  `NON_CRITICAL` excludes property events from the recovery store, not the property from an ordinary graph save.
  `[CERT-doc]` `niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/sys/Flags.txt:47-52` (`Flags.java:199,222`).
  A power cut before the next save can lose those changes (`aOveviewSRAM_Recording.txt:21-31`).
  `toolbelt/lint-persist-hot-write.sh` WARNs on timer writes below 60 s unless the slot is `TRANSIENT` or
  `NON_CRITICAL`. Its `changed()` check skips only `TRANSIENT` slots. The time threshold is kit policy.
  `[ev: corpus B1462 §1462.2]` `[ev: issue #1323]`
- **What does this module lose on a power cut? Ask one question per file or history the module writes**
  `[ev: corpus B1487 §1487.3.5]` (4.14.0.162; the recovery service, recorders and save classes are identical in
  4.15.6.20, `[ev: corpus B1487 §1487.7]`). A hard cut loses the open 4096-byte page of each history written in the
  last 5 minutes (about 340 numeric records) unless the DataRecoveryService replays it, a 10-block alarm cache, and
  every file outside the three recorded spaces (component tree, history, alarm): module files are never recorded.
  - Is it a history? Compare its interval with the 5-minute close: the loss window is the smaller of 340 records at
    that interval and the save period.
  - Is it a file? Write `.tmp`, sync it, move it atomically (the protocol above).
  - Is it exported? A history or alarm a client must keep is exported, not backed up (the table above).
  - Is the rebuildable, high-churn slot flagged Non-Critical (the bullet above)?
  - No lint checks this yet.
- **A timed operator override survives a restart and still ends on time — if it was saved.** `in8`, `in1`,
  `fallback` and `overrideExpiration` persist; `in2`–`in7`, `in9`–`in16` are TRANSIENT (`BNumericWritable.java`).
  At `started()` `WritableSupport` re-arms `auto` for the time left, or calls `auto()` at once when the expiry
  passed while the station was down (`WritableSupport.java:101-115`). A module that writes a writable's input
  from code writes a TRANSIENT level: it must write it again after every start. `[ev: corpus B1462 §1462.3]`
- **A module's own audit row says what the module wrote, user included.** `Sys.getAuditor()` is the station's
  `BAuditHistoryService`; `audit(new AuditEvent(op, target, slot, oldValue, value, userName))` lands in
  `AuditHistory` with `userName` as passed, not the session user (seen live on 4.14.0.162). Pass the real
  operator's name from the action's Context, never a fixed module name that reads as a person, and do not treat a
  module-written audit row as proof of who acted. `[ev: corpus B1462 §1462.10]`
- **Automatic changes an operator will ask about need their own audit record.** The station writes none for them: a
  record needs a user in the Context and a timer invokes with a null Context [CERT]
  (`V=organized/baja/baja/vineflower`: `V/com/tridium/sys/schema/ComponentSlotMap.java:1365-1367`,
  `V/com/tridium/sys/engine/NClockTicket.java:98`). The cases: an override that expires, a trip, an auto-reset, a
  sync, a scheduled job. Seen live (a lab station, 4.14.0.162, 2026-11-30): an override that the station ended after
  60 s left no record for its end. `[CERT-live]` `[ev: corpus B1477 §1477.6]` Rule: the module writes its own
  `AuditEvent` (six strings: `V/javax/baja/security/AuditEvent.java:32`) through `Sys.getAuditor()`, with an actor
  name that reads as a machine, never as a person; Tridium does this for a change it makes at start-up,
  `*** StationStartUp ***` (`V/com/tridium/user/AutoLogoffSettingsTransferUtil.java:102`) [CERT]; and a test reads
  the record back. This agrees with the row above: for a change a person started, the person's name from the
  Context; for a change nobody started, a machine name. `[ev: corpus B1477 §1477.2]` No lint checks this yet.

## Schema-safe evolution
- **When a slot's shape MUST change and ADD-new-and-link is insufficient, use a `started()` self-migration:** (a) ADD the new typed slot; (b) in `started()` (or `atSteadyState()` if the station may carry saved data to migrate), detect the orphaned dynamic slot by name — `get(oldName) != null && getSlot(oldName).isDynamic()` — copy its value to the new slot, then remove the old slot; (c) leave the old slot deprecated-but-present for one release cycle until confirmed no station carries the old form. `BModule` is `final` with no `upgrade()` or `migrate()` callback; whole-station migration is the offline `migration-rt` tool (`BIFileMigrator` + converter SPIs) and is NOT available in-component. [ev: corpus B754 §754.3 · started-self-migration-recipe]

## Write-path & overlap `[ev: corpus B816]`
- **`set()` runs on the CALLING thread; only the raw value store is locked:** a servlet/Workbench write and an engine `execute()`/Clock callback on the SAME component serialize ONLY for the raw store (`synchronized(this.instance)`, last-writer-wins, no torn value). Their CALLBACKS — `changed()` and link propagation — run OUTSIDE that lock, synchronously, and CAN interleave; `changed()` is re-entrant (a `changed()` that calls `set()`/`schedule()` recurses on the stack). Overlap bugs are real and live in the CALLBACKS, not the store. `[ev: corpus B816]`
- **A dashboard write to a LINK-TARGET slot LANDS, then is silently overwritten:** the `Flags.LINK_TARGET` bit is advisory metadata checked ONLY at link-CREATION in the wiresheet — never by `set()` nor `canWrite()`. A manual write to a link-driven slot sticks only until the next source propagation re-`set`s it (no rejection, no exception). A write to a NON-linked `OPERATOR` slot does stick. The UI must NOT imply a link-target write persisted. `[ev: corpus B816]`
- **A `Transaction` is NOT cross-thread atomic:** it queues ops and replays them FIFO through the same per-slot lock; there is no global lock across the batch and no cross-batch isolation — the engine thread can observe a half-written multi-slot state. Do not rely on a Transaction to hide interleaving. `[ev: corpus B816]`

## Staging & interlocks
- **An interlock that must not drop concurrent requests uses a FIFO queue, not a single slot:** `Deque<Integer>` (`ArrayDeque`, stdlib, no Baja type); dedupe active/pending/queued on request; `pollFirst` on terminate. A single `waitingUnit` int silently loses the 3rd request. [ev: bitácora rt-hardening §1]
- **Guard a capability-scoped resource token by that capability before granting it:** units without `hasDefrost` were holding the interlock token for its full duration and blocking others — filter `getHasDefrost()` before the token is granted. [ev: bitácora coldroompan-rt-hardening §4 row A]
- **A per-output HOA mode is a PERSISTED double 0/1/2 — never `Flags.TRANSIENT`, on BOTH the facade and the control end — and the priority is structural — defrost > HOA > auto:** re-apply the outputs whenever the mode changes. The earlier "TRANSIENT, restart → Auto" form is SUPERSEDED: an HOA/mode slot (and every other operator choice) is an operator decision that must survive a restart, and a TRANSIENT facade source linked into a persisted control slot overwrites the control slot with its default on every restart (the link pushes the facade value at start). A restart that must fall back to Auto is a stated design choice in the module doc, not a flag side-effect. [ev: bitácora 5cuartos §5] [ev: retro panccadia-persistent-config-hoa Δ1] (Lint half — an OPERATOR `*Mode`/`*Hoa` slot carrying `TRANSIENT` → FAIL — is owed; see the kit `open_issues` in `toolbelt/kit-state.sh build-state`.)

- **With amps + command you get TWO near-free alarms — add BOTH:** CMD ON + no amps past the prove-delay = failed start; CMD OFF + amps present = stuck contactor (critical). Easy to write the first and forget the second. [ev: retro comppan-fase1-staging · L5]
- **A mode that holds an output OUTSIDE the command edges needs its own apply method wired into every setter:** a `continuous` fan runs with no edge firing, so `applyFanRunMode()` must be called from `atSteadyState` + `changed(modeSlot)` + defrost-exit, and every other writer of that output (e.g. `applyHoaOutputs`) must honor it — audit every code path that sets a decoupled output. [ev: retro coldroompan-fan-mode-defrost · L11]
- **Ship an additive control phase DORMANT behind a config default (e.g. `suctionBand > 0`) so a fresh jar behaves exactly like the prior phase until commissioned:** the prior test suite leaves that config at default, stays green unchanged, and guards backward-compat for free. [ev: retro comppan-fase2-pressure-modulation · L12]
- **For position-derived behavior (staggered startup), self-order by a GUARDED sibling tree-walk, not a coordinator component:** walk `getParent()`/`getChildren(BRoom.class)` in slot order inside a `try/catch → return 0` to derive plant-wide position — no new `@NiagaraType` coordinator + palette entry. [ev: retro soft-start-staggered-startup · L14]
  **The walk is in slot order, so the design is fragile.** A station starts the siblings of a parent in slot order, and
  a point runs its extensions in slot order (`com/tridium/sys/engine/EngineManager.java:82-86` in vineflower baja
  4.14.0.162, `[ev: corpus B1416 §1416.1]`; live, the order reverses after a reorder, `[ev: corpus B1464 §1464.2]`). A
  reorder in Workbench or a copy changes who is first with no code change. Either keep the position in a stored index
  slot [INFER], or accept the order and write it in the design. The same holds for one source that serves several
  links: it serves them in activation order, and editing a link moves it to the end (`SlotKnobs.java:68-76`,
  `ComponentSlotMap.java:1097-1098`; the edit case is [INFER], `[ev: corpus B1468 §1468.1]`).
  The reorder tool says the same: slot order is behaviour (`mcp-n4-kit/README.md:1614-1617`, `n4_reorder_slots`).
  No lint reads an order dependence yet; it is a read by hand (`ORCHESTRATION.md` § 3.b item 12).

- **HOA manual-override pattern for a control component:** one `double` `@NiagaraProperty` per output (`SUMMARY|OPERATOR`, `0=auto / 1=on / 2=off`), passed into the pure core via an overload with an all-AUTO array (keeps prior tests unchanged); apply the override LAST — OFF excludes from rotation, ON forces true ONLY if `(now − cmdSince) >= minOff` (never short-cycle); add the mode slots to `changed()`. [ev: retro hoa-manual-override-slots-pattern · L22]

## Zero-demand / idle state `[ev: corpus B819 §819.4–819.5]`

Six-point doctrine for any staged or modulated control component. Author the idle/demand gate before writing the staging or modulation logic.

1. **Demand is a first-class gate — never skip it on a valid setpoint.** If the process variable is in-band and demand is zero, the actuator is off. Do not conflate "a setpoint is present" with "there is demand."
2. **NaN / invalid setpoint ≠ demand — guard with `Double.isFinite` or `getStatus().isValid()`.** See anti-pattern below.
3. **Every staged process declares an explicit idle state.** The idle state is a named phase in the phase machine (see §RT control logic §805.9 STATES layer), not a side-effect of demand being zero. Calling it out prevents control-path fallthrough.
4. **Expose a "why running" surface.** A `TRANSIENT|SUMMARY|READONLY` `String` slot (e.g. `activeReason`) updated on every demand transition lets an operator know whether the rack is running because of demand, manual override, or pre-cooling. A `null` / empty string on idle.
5. **HOA OFF lockout dominates — respect it even when demand is non-zero.** Off lockout overrides demand; a demand that would stage up while OFF is held must NOT fire.  The dominant order is: OFF lockout > demand gate > staging logic.
6. **minOn / stageDelay guards apply in BOTH staging directions.** A minOn floor prevents short-cycling on stage-up; an equivalent stage-down timer prevents hunting. Author them together — a stage-up guard with no stage-down guard ships half the protection.
7. **A permanent-minimum floor needs an ENABLED low-pressure cutout that overrides it.** A "keep N units always on" floor (`minStagesOn` > 0) shipped while the LP floor (`suctionLowLimit`/`*Cutout`, 0 = disabled) stayed at 0 holds a compressor on with every solenoid closed. An LP "limit" that sheds ONE stage per `stageDelay` while respecting `minOn` is NOT a safety cutout: a true cutout overrides `minOn` and the floor and stops immediately. `lint-config-sanity.sh` CS4 WARNs the combination of defaults (nonzero floor + zero cutout in one class). `[ev: retro panccadia-commissioning-lessons Δ3]`
8. **`lint-demand-scope.sh` WARNs** on a control method that reads a process variable with no demand input in scope.

**The NaN setpoint hazard (B819 §819.3):** an unguarded numeric setpoint (`suctionSetpoint`, `tempSetpoint`) causes a silent modulation freeze. The demand gate still turns the rack off at zero demand, but with demand present every comparison against the NaN band (`suction > hi`, `suction < lo`) is false, so the modulation silently holds its stage count instead of falling back. Always guard before entering the staging / modulation path:

```java-pseudo
if (!Double.isFinite(setpoint) || !setpointSlot.getStatus().isValid()) {
    // → idle: turn off, clear demand, return
}
```

`getStatus().isValid()` covers `BStatus.NULL` / `BStatus.FAULT` / `BStatus.STALE`; `Double.isFinite` covers NaN and ±Infinity from a detached link. Both guards are needed — a linked slot can carry a finite value with an INVALID status when the source is faulted.

**Every staging comparison names its fallback.** A comparison with NaN is false in both directions, so `demand > stageOn` and `demand < stageOff` both stay false and a stage freezes where it is; decide explicitly what NaN or an invalid status means (hold, stage off, or a safe count) before the comparison, in the pure function. Wiresheet logic hides it further: a vendor Expr block evaluates a null on a Double/Float input as NaN, but on an Integer/Long input it keeps the LAST valid value (and a NaN input becomes 0), and a Boolean input also keeps the last value (4.15.6.20 guide `EngNotes/aHandlingNull_ExprComponent.txt:13-17` "In a math expression, if a Double or"; behaviour not verified in code). `[ev: retro devguide415-r2-runtime-contracts-formats Δ9]` `[ev: corpus B1353 §1353.2]`

## Linking across custom modules

### Link lifecycle — gating and reacting `[ev: corpus B958 §958.1–958.2]` `[ev: corpus B1309 §1309.2]` `[ev: corpus B1316 §1316.3]`

- **Check before linking.** Call `target.checkLink(source, sourceSlot, targetSlot, cx)` and require `isValid()`.
  After standard checks pass, `checkLink` calls `doCheckLink(BComponent src, Slot from, Slot to, Context cx)`.
  Override it to return `LinkCheck.makeInvalid("reason")` or `LinkCheck.makeValid()`.
  `[CERT]` `organized/docSource/docSource-doc/extracted/baja/javax/baja/sys/BComponent.java:1580-1585`, `:1596`.
  **Activation is separate.** `linkTo` activates direct links automatically. Adding a `BLink` as a dynamic property
  on a running component activates it. `[CERT-doc]` `niagara-help/versions/4.15.6.20/devguide-clean/links.txt:80-84`
  `[CERT]` `BComponent.java:1776-1782`: `linkTo` adds a transient link and activates it without calling `checkLink`.
  Unlike Workbench link pads and BOX `checkLink`, `add(name, new BLink(...))` and `makeLink(...)` skip that check.
  The running component's slot map checks permissions instead, except for a null Context or a super user
  (`organized/baja/baja/vineflower/com/tridium/sys/schema/ComponentSlotMap.java:1684-1685`).
  `toolbelt/lint-code-link-check.sh <src-root>` WARNs a method that calls `.linkTo(` or `new BLink(` and never calls
  `checkLink(`. It cannot tell if you used the result. It skips `-wb`; `// link-check-ok: <reason>` above a method
  waives it. The checked route refused a second link into the same slot ("Target property is already linked", live,
  4.14.0.162). With unchecked links the target may hold the value of whichever source changed last `[INFER]`.
  [ev: issue #1253] [ev: corpus B1468 §1468.1]
  [ev: retro devguide415-runtime-api-corrections Δ10] [ev: retro devguide415-r2-runtime-contracts-formats Δ3]
  [ev: retro r8-t9e-status-links Δ2]

  ```java-pseudo
  @Override
  protected LinkCheck doCheckLink(BComponent source, Slot sourceSlot,
                                  Slot targetSlot, Context cx) {
      if (targetSlot == myInputSlot) {
          if (!source.getType().is(BRequiredType.TYPE))
              return LinkCheck.makeInvalid("source must be a BRequiredType");
      }
      return LinkCheck.makeValid();
  }
  ```

- **`added(Property, Context)` / `removed(Property, BValue, Context)` react to link creation/removal:**
  these callbacks fire whenever a link is added to or removed from the component.  Guard with
  `bValue instanceof BLink && isRunning()` so you only react to link additions during a running session
  (not slot loads at startup). Use `removed(Property, BValue, Context)` symmetrically to tear down
  anything `added()` set up.

- **A programmatically added reciprocal link is INDIRECT — built from a `BOrd`, from the source's handle ORD:**
  when `added()` creates a back-link (e.g. wiring the source's offset back into this component), use:

  ```java-pseudo
  if (checkLink(sourceComponent, sourceSlot, mySlot, cx).isValid()) {
      BOrd srcOrd = sourceComponent.getHandleOrd();          // survives renames and moves
      add(null, new BLink(srcOrd, sourceSlot.getName(), mySlot.getName(), true));
      //                                                                  ^^^^ enabled
  }
  ```

  The link is indirect because its source is a `BOrd`; the 4th argument is `boolean enabled`, not an "indirect" flag
  (`BLink.java:254`, `public BLink(BOrd sourceOrd, String sourceSlot, String targetSlot, boolean enabled)`). Take the ORD
  from `getHandleOrd()`, as `makeLink`'s javadoc advises (`BComponent.java:1608`), not `getOrdInSession()`. Keep
  `linkTo(...)` for UI built in code: its TRANSIENT direct link is never persisted.

  **Why indirect?** A direct link embeds a hard reference — if the target component starts before the
  source during a station restart, the link is unresolvable and silently breaks.  An indirect link holds
  the source as an ORD and resolves it lazily, surviving any startup ordering.  The first-party comment
  in `componentLinks-rt` states this verbatim: "we cannot guarantee the order in which the components
  will start when the station is restarted." `[ev: corpus B958 §958.2]`

- **Read a code-built link back — the licence link capacity faults it silently:** inside a station, activating a link
  past the licence's `globalCapacity` link limit sets the link's `fatalFault` and logs only
  `Exceeded link limit for globalCapacity`; that link then propagates nothing (`BLink.java:373-378`, `:661`). After
  adding links in code, check `link.isActive() && !link.isFatalFault()` (`BLink.java:347`, `:824`) and surface a
  failure instead of assuming the link runs. [ev: retro devguide415-runtime-api-corrections Δ10]

- **A value linked ACROSS two custom modules is a plain `double` (0/1/2), never a shared frozen-enum type:** an enum link requires the identical type on both ends, which forces module-B-rt to depend on module-A-rt, and the custom-module dependency DSL is non-trivial (`compileOnly(files(...))` does not reach the plugin classpath; the plugin auto-includes only Tridium modules). A `double` links with zero dependency; Workbench shows 0/1/2. The deleted `BHoaMode` was such an enum — a leftover reference surfaced live on the JACE as `Missing class ModuleA:HoaMode`. [ev: bitácora 5cuartos §5]
- **A discrete selector used ONLY as an internal slot is a `BFrozenEnum` (registered in `module-include.xml`), NOT a double — the plain-double rule above is for values linked ACROSS custom modules only:** e.g. `BFanMode` internal config is a frozen enum. [ev: retro coldroompan-fan-mode-defrost · L19]
- **`BIUnlinkableSlotsContainer`: implement to keep specific child slots operator-writable but never a link source or target** — `HIDDEN` removes a slot from ALL UI; `BIUnlinkableSlotsContainer` keeps it visible in the property sheet and writable by an operator but excluded from the wiresheet link picker. Use case: a setpoint or HOA override slot that an operator must set by hand and must never be driven by a link. `[ev: corpus B735 §735.4]`

### BConverter and cross-type link STRIP pattern `[ev: corpus B871, B928]`

- **One converter per link — no framework multi-hop:** `BConversionLink` holds exactly ONE `BConverter` slot. There is no framework facility for chaining converters across a single link. The `@Adapter(from, to)` registry auto-selects a converter by type pair.
- **Three status patterns:** PROPAGATE (`Status → Status` copies the `BStatus` bitmask end-to-end), STRIP (`Status → plain`: converter unwraps the value; status bitmask is NOT forwarded), INJECT (`plain → Status`: wraps a raw value in a `BStatus`).
- **STRIP gotcha — null/fault source holds last-good target, does NOT surface fault:** a `Status → plain` converter (e.g. `BStatusNumeric → double`) on a heterogeneous link fires inside `propagate`. When the source status is `null`, the STRIP converter returns the **unchanged target value** (last-known-good) — NOT null and NOT NaN (`converters-rt` vineflower 4.14.0.162 `BStatusNumericToBoolean.java:49`); a faulted, down or stale source still has its value converted and its status bits dropped. The fault is silently absorbed at the conversion seam; the target slot never sees an invalid status. This is architecturally correct (preserves last-known-good across a type seam) but violates the "degrade honestly" rule if the author expects fault to propagate. **Rule:** always check `BStatus.isValid()` on the SOURCE side of a cross-type link before trusting the target value; do not assume a faulted source drives the target to null/fault. `[ev: corpus B871 §871.4]`
- **Enum → double bridge is ordinal-only (lossy):** an enum→double converter returns the enum's ordinal. The semantic tag is lost; a round-trip through a `double` destroys enum identity. `[ev: corpus B871 §871.2-3, B928]`
- **`BConversionLink` stale-converter rule — delete and re-create the link after retyping a source slot:** the converter is persisted at link-creation and chosen ONCE by the `@Adapter(from, to)` registry; when the source slot's type later changes, `propagate()` applies the OLD converter with no try/catch — the result is either a SEVERE-abort (throwing converter) or a silently wrong value (coercing converter). The framework does NOT re-select the converter on retype. Fix: after retyping the source, delete the link and create a new one so the registry picks the correct converter. `[ev: retro module-hardening-failure-modes-deltas Δ8]`
- **`bog-audit.sh` reads a saved station file for the STRIP pattern** `[ev: issue #1271]`: CHECK25 WARNs a conversion link
  whose converter is `Status<Numeric|Boolean|Enum>To<plain>` into a writable's `in<N>` or a saved action, or one hop
  before a writable or saved action. A direct `<a n="..." f="..."/>` flag override identifies the action on that
  component. Each link on the action path must be directly on a component and both handles must be unique.
  Default flags may leave no marker: silence does not rule out an action. This file-only check cannot
  establish whether a command ran. A status-to-status link and a strip link used only for display stay clean.
  CHECK26 WARNs a link from a
  point or proxy point into a kitControl math, logic or switch object that saves no `propagateFlags`, since the default
  mask lets a faulted, down or stale input give an ok output. Both rows say "status bits are dropped here: set
  `propagateFlags` or keep the status type end to end". The converter returns the unchanged target for a null source
  (`BStatusNumericToBoolean.java:49`, 4.14.0.162, read again for this check). `[ev: corpus B1468 §1468.2]`
  `[ev: corpus B1468 §1468.3]` `[ev: code BStatusNumericToBoolean.java:49]`

### Dangling link silent degradation `[ev: retro module-hardening-failure-modes-deltas Δ6]`

An unresolvable link (source ORD throws `UnresolvedException`) leaves the target slot at its stale value indefinitely. **No fault, no alarm, and no visible error are raised on the target side.** A cross-station link re-resolves only if the source component mounts at exactly the same ORD as was stored.

**Rule:** if a cross-station or cross-module value must be known-fresh, add an explicit staleness watchdog alongside the target slot — a `BNumericPoint` last-ok timestamp (or equivalent heartbeat) that fails-stale when the source stops updating. Audit inbound link ORDs with `bog-nav --slot` before renaming or moving a source component.

**Lint candidate:** `dangling-link-watchdog` — flag a cross-station link target with no nearby stale/heartbeat check in the same component.

## Composition & organization
- **Above ~12–15 flat slots, compose into child components (one per concern) and keep config separate from live-state — don't sprawl a flat slot wall:** Honeywell modules distribute by containment (one child BComponent per concern: timing / outputs / hoa / freeze), tunables in a frozen `config` child, value + `BStatus` on the component; a 25-slot flat `BEvaporatorUnit` is the smell. [ev: corpus B737/B749/B750 · L21] The verify gate's `slot-wall` row (`verify-module.sh --src`) WARNs above 15 `@NiagaraProperty` in one class, and FAILs in a strict module (`modularity: strict` in `<module-root>/MODULE-MAP.md`, `types/structure.md` § Module map). `[ev: retro modularity-strict-new Δ5]`
- **NEW modules: decompose by CONCERN from the first version — size thresholds as review smells:** a `BComponent` whose hand-written body (excluding the slotomatic `BEGIN/END BAJA AUTO GENERATED CODE` regions) exceeds ~800 lines, or mixes 3+ concerns (e.g. defrost + drip + restart sequencing + freeze protection + HOA in one unit), splits each concern into its own pure class — and into a child component per concern where the concern owns slots (rule above). A pure method over ~80 lines is a review smell. Reference point: kitControl ships one function per component. In a module with no map or a `modularity: legacy` map these thresholds are advisory (a review question, never a hard gate): `toolbelt/lint-size.sh` reports them as WARN rows, run by `report-module.sh` after every build (`METHODOLOGY.md` § Conformance rules); in a `modularity: strict` (new) module they are a gate (FAIL rows, below). Existing deployed modules are NOT restructured to meet them (`METHODOLOGY.md` § Schema / upgrade safety). [ev: retro decision-logic-decomposition Δ2] A module with a module map is measured more widely: every method of every class, a `BComponent`'s callbacks included, from the line of its name (a wrapped signature counts from its first line); the class and method rows WARN in a `modularity: legacy` module and FAIL in a `modularity: strict` (new) one. `[ev: retro modularity-strict-new Δ4]` In both map modes a `BComponent` that imports a `model/` peer and keeps more than 15 hand-written branches (`if`, `case`, `for`, `while`, `catch`) WARNs `adapter-branches`: move the decisions into the pure class (WARN only until the budget is calibrated). `[ev: retro modularity-gaps Δ5]`
- **Deduplicate before you split:** when no class is over the size smell, the line savings are in duplicated helpers,
  and splitting a file that is not large only adds lines. A second copy of existing logic (in this module or a sibling
  module of the same GROUP) becomes one shared, unit-tested helper that every caller uses (`METHODOLOGY.md` § rt "One
  shared helper per concern"); the move keeps the callers' output unchanged and tests the helper first (`BUILD-LOOP.md`
  § 5). `[ev: retro modular-line-efficient-quality Δ1]`
- `lint-duplicate-helper.sh` WARNs on a second copy of a helper in a module (same 8+ statement body).

### UX/legibility ranked checklist `[ev: corpus B748 §748.2]`

Six changes that fix wire-sheet and property-sheet overload, ordered by impact ÷ cost:

| # | Change | Cost | Notes |
|---|--------|------|-------|
| 1 | **SUMMARY pin curation** — real I/O = `SUMMARY`, internal state = non-summary, engine callbacks = `HIDDEN` | trivial · flag-only | Declutters the wire sheet immediately; no structural change. Do items 1 + 3 in the same pass. |
| 2 | **Compose flat slots into child components** (one child per concern) | medium · structural | One careful pass per module; the structural change that reduces the flat-slot wall permanently. |
| 3 | **Units/precision facets on every temp / pressure / percent slot** | low · facet-only | Applies to all SUMMARY-flagged numeric pins; pairs with item 1. |
| 4 | **Distinct icon per block type** | low · one SVG resource | See `types/logic-authoring.md §Adding a block icon`. Polish — do after items 1–3 are done. |
| 5 | **Pre-wired palette assembly templates** | low · resource-only | A `module.palette` assembly covering the most common wiring (`types/structure.md` § Palette assembly templates; a palette entry is not a `.ntpl`). Discoverability improvement. `[ev: corpus B1325 §1325.2 C1]` |
| 6 | **Semantic tag dictionary** | medium | See §Ship a tag dictionary below; enables NEQL queries and navigation. |

**Sequencing rule:** 1 + 3 are same-day flag/facet passes; 5 is a resource add; 2 is the structural one (plan carefully); 4 + 6 are polish and discoverability improvements.

## Logging
- **A plain non-`BObject` helper class compiles and bundles into the jar — use one for logging:** N4 has no public
  `javax.baja` logging-service API; the station's own `BLoggingService` (the DebugService) is private
  `com.tridium.logging`, so importing it trips `lint-private-api-import` `[CERT]`
  `organized/baja/baja/vineflower/com/tridium/logging/BLoggingService.java:67`. A shared
  `java.util.logging.Logger.getLogger("<module>")` lets an engine-thread handler log-and-swallow a throwable instead
  of discarding it. [ev: retro coldroompan-rt-hardening #3]

## Regenerating slots
- **Adding a slot to an already-generated component regenerates cleanly:** hand-write the annotation + a matching AUTO stub that only has to compile, then run `slotomatic` — it re-derives the AUTO region and updates the type hash. Slotomatic is authoritative; a fix only in the generated region reverts on the next regen. [ev: retro coldroompan-rt-hardening #1]
- **In the `build.sh`/slotomatic flow, annotation-ONLY is sufficient — no AUTO stub required:** `build.sh` runs slotomatic BEFORE javac, so a facade's 26 new `@NiagaraProperty` annotations compile with zero hand-written stubs. The AUTO stub is needed only when compiling WITHOUT slotomatic (IDE partial builds). Keep "annotation + stub" as belt-and-suspenders, not the requirement. [ev: retro coldroompan-dashboardpan-freeze-stat-leds #2]
- **Slotomatic verbatim-expression triage — a javac error on the AUTO region means look at the ANNOTATION:** `@NiagaraProperty(defaultValue=…, flags=…)` values are emitted verbatim into the AUTO region as Java expressions without evaluation. A bad-type `defaultValue` (e.g. a `String` literal for a `double` property) or a mistyped `flags` constant (e.g. a typo in `Flags.*`) surfaces as a javac error on the GENERATED file. The root cause is always the annotation; do NOT edit the generated code — fix the `@NiagaraProperty` annotation and the error disappears on the next slotomatic pass. `[ev: retro module-hardening-failure-modes-deltas Δ13]`

## Pure-class extraction — test the decision before you wire it

Run hours, tariff periods, sunrise and sunset are already written and tested: `types/algorithms.md`.
`[ev: issue #1774]`
- **Extract any inline timing/safety/decision logic in a BComponent into a ZERO-Baja pure class FIRST, test it (with bite assertions), confirm it compiles, THEN wire it into the BComponent:** the untested inline subsystem is exactly what ships the field bug — `BDefrostController`'s interval/interlock/terminate math was inline with no pure class and shipped the `started()`/interval defrost bug; a `nextDelayMs()` unit test (with a `|elapsed| > 3·interval → interval` future-clock guard) would have caught it. [ev: retro qa-stack-pure-tests-and-defrost-untested-gap · T2]
- **For a stateful controller, keep the decision core a stateful Baja-free instance with one `step(now, inputs, Cfg)`; the BComponent is a thin slot adapter** (reads slots → builds inputs → calls `step` → writes outputs). JUnit drives `step` over advancing time. Run it with `toolbelt/run-pure-test.sh <rt-dir> <pkg> <PureClass> <TestClass>`. [ev: retro comppan-fase1-staging · L6]
  Keep each `Cfg` field's default equal to the default of the slot the adapter fills it from, or a pure test built
  from `new Cfg()` runs a configuration the station never starts with: `toolbelt/lint-adapter-cfg-default.sh
  <module-root>` WARNs each pair that differs (audit 2026-10-03 A7-D1).
  For a scenario over time (staging, timers, interlocks), write it as a **logic series** — a CSV of timed inputs
  and expected outputs stepped through the core by the kit's `n4kit.series.LogicSeries`; the first mismatch names
  its line, step, output, expected and actual value. Recipe: `build-verify.md` § Logic series. [ev: retro o12-logic-series Δ1]
- **A control phase that changes only an INPUT to the existing decision needs NO change to the stable core — push the new logic to the BOUNDARY (the adapter that feeds the core):** e.g. floating suction recomputes the setpoint the core already consumes, done in the slot adapter, so the proven core control and its unit tests stay untouched. (Builds on the thin-adapter/stateful-core split above · L6, and the dormant-phase-behind-a-default rule · L12.) [ev: retro comppan-fase3-floating-suction]
- **NEW modules: the pure core's `step()` is an ORCHESTRATOR of named phase methods, not one long method with numbered comment sections:** e.g. `computeAvailability()` → `computeTarget()` → `countRunningForStaging()` → `selectUnitToStart()/selectUnitToStop()` → `applyHoaOverrides()` → `applySafetyEnvelope()`. Every count used in a comparison is produced by ONE named method whose javadoc states its MEMBERSHIP rule (AUTO / HAND / OFF / locked / about-to-stop); two quantities compared against each other use the same membership rule, or the difference is named. Every `pick*`/`select*` helper enforces its OWN eligibility filter (mode, out-of-service, min-on/min-off) rather than trusting the caller. The live failure this prevents: an "available" count excluded OFF units while the adjacent "on" count still included the unit about to be forced OFF, so setting one unit to OFF shed a DIFFERENT running unit through a most-hours picker that had no mode filter. Existing deployed modules: see `METHODOLOGY.md` § Schema / upgrade safety (no restructure for its own sake). [ev: retro decision-logic-decomposition Δ1]

## Tridium rt idioms to adopt (full catalog: corpus B730)

Distilled from a docSource survey of control-rt/kitControl-rt (BControlPoint, BQuadMath, BRaiseLower, BSequence, …). Adopt these; the corpus block B730 has exemplar file:line for each.
- **Compute into a working value, commit only on real change** — mutate the passed `BStatusValue`, NEVER write `out` directly (re-enters `changed()` → loop). `if(!out.equivalent(working)) out.copyFrom(...)`.
- **No-reentrancy invariant — outputs must NOT appear in the `changed()` filter:** the write→changed→execute loop cannot form iff `execute()` writes only outputs and `changed()` dispatches on inputs+config only (the structural version of the BRoomPanel flood bug, as an rt invariant). [ev: retro comppan-fase1-staging · L9]
- **Degrade honestly** — check `getStatus().isValid()` on every sensor; force output `null`/`fault` when inputs insufficient; propagate aggregated input status to the output (`out.setStatus(propagate(...))`). A bad probe → fault, not a false reading that trips a bogus alarm.
- **`changed()` = `super` + `if(!isRunning())return` + dispatch on WHICH slot + a deadband/significance guard before writing a slot back** (kills relay chatter through a feedback link). **`changed()` dispatch is SYNCHRONOUS on the same stack — a slot write from inside `changed()` immediately calls `changed()` again on the same call stack; an unconditional write produces a `StackOverflowError` (NOT a queue flood); a deadband guard is therefore a CORRECTNESS requirement, not just an efficiency hint; never write a slot unconditionally from `changed()`; `fireDirectCallbacks()==false` prevents this on an offline .bog.** `[ev: retro module-hardening-failure-modes-deltas Δ1]`
- **`toolbelt/lint-changed-self-write.sh <src-root>` WARNs the unguarded write-back:** inside `changed(Property p, ...)`
  a branch for a property `X` (`p == X`, `p.equals(X)`) that calls `setX(...)` or `set(X, ...)`, directly or through one
  same-class helper, with no `if` before the call that compares the new value with `getX()` (`!=`, `!equals`, a
  deadband) is a stack overflow waiting for a different value; two branches that write each other WARN too. A
  `StackOverflowError` is an `Error`: a `catch (Exception)` around the callback does not stop it and it reaches the code
  that made the first `set` (the `catch (Exception)` part is `[INFER]`). `// self-write-ok: <reason>` on the line above
  silences one call. [CERT-doc] `niagara-help/devguide-clean/execution.txt:42` (async actions break feedback loops).
  [ev: issue #1269] [ev: code ComplexSlotMap.java:637] [ev: code ComponentSlotMap.java:705-712]
- **Callback contract** `[ev: retro n4-course-slots-components-contracts Δ3]` `[ev: corpus B1232 §1232.2]`: `changed`/`added`/`removed` also fire while the BOG decodes, so `if (!isRunning()) return;` is the first line after `super`; recompute derived and counter slots in `descendantsStarted()` and flag them TRANSIENT. Startup work goes in `started()` (or `serviceStarted()`), never only in `stationStarted()`: the station calls that once at boot, never for a component added to a running station `[ev: corpus B1416 §1416.3]`. Check: `toolbelt/lint-lifecycle-guard.sh` (WARN, advisory: LG1 a callback whose first statement after `super` is not an `isRunning()`/`Sys.atSteadyState()` guard, LG2 `stationStarted()` work with no start counterpart). `[ev: retro course-coverage Δ23]`
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/station.txt:24-30` (startup order: `started()` and
  `descendentsStarted()`, then `stationStarted()`, then `atSteadyState()`). Not documented by Tridium: that `changed`
  fires while the BOG decodes (the `isRunning()` guard) and that `stationStarted()` is not called for a component
  added to a running station.
- **Keep `started()` and `stopped()` short, and know what `Flags.NO_RUN` skips** `[ev: corpus B1304 §1304.2 row 1]`
  `[ev: corpus B1416 §1416.1]`: the devguide says the two callbacks "should be kept short; any lengthy tasks should be
  spawned off on another thread". The engine calls them in line: `EngineManager.start` runs `started()` and then starts
  each child in slot order on the same thread, and `stop` does the same, so a slow `started()` or `stopped()` holds up
  every component after it (`com/tridium/sys/engine/EngineManager.java:74-90,115-127`, 4.14.0.162). Hand the slow work
  to a worker, a job or a named executor ("Off-engine work" below); `toolbelt/lint-async-blocking.sh` WARNs a blocking
  call in both. `Flags.NO_RUN` (0x20, `n`) on a property keeps its child out of that cascade: the start loop skips it
  (`EngineManager.java:84`) and `ComponentSlotMap.start()` returns at once for a component whose property in the parent
  has the flag, even for an explicit `child.start()` (`ComponentSlotMap.java:1386`). That child and its subtree get no
  `started()`, their links are not activated, `isRunning()` stays false, `Clock.schedule` on them throws
  `NotRunningException` (`EngineManager.java:321-322`), and a `stop()` of a component that never ran does nothing
  (`ComponentSlotMap.java:1421-1422`). Set it only on a child that must stay inert; a module that adds the flag to
  a child it still expects to run has a component that never starts and raises no error.
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/execution.txt:22,24` ("may be suppressed using the
  Flags.NO_RUN flag on a property"; `started()`/`stopped()` "should be kept short"); the flag value is
  `niagara-help/versions/4.15.6.20/source/baja/javax/baja/sys/Flags.java:188`. Not documented by Tridium: that a
  slow callback delays the components after it, and what a `NO_RUN` subtree does when started; both rest on the
  4.14 source cited above (4.15 not compared).
- **A validator does not guard link-fed values** `[ev: retro n4-course-slots-components-contracts Δ4]` `[ev: corpus B1232 §1232.4]`: `IPropertyValidator.validateSet` runs only when `setRequiresValidation(cx)` is true — a context with a user, `forceValidate`, or a `username` facet (vineflower baja 4.14.0.162 `com/tridium/sys/schema/ComplexSlotMap.java:490,895,989`); link propagation passes a null Context, so clamp link-fed values in the logic as well. The veto message is a `LocalizableRuntimeException(module, key)` whose key exists in `module.lexicon`.
- **Write a status value once** `[ev: retro n4-course-slots-components-contracts Δ6]` `[ev: corpus B1253 §1253.3 K1]`: `setOut(new BStatusNumeric(v, status))`, never `getOut().setValue(v)` then `getOut().setStatus(s)` — two propagations, and links fire between them. Run-state slots (`busy`, `submitting`) are TRANSIENT; generated ids are made in `started()` and persisted, never TRANSIENT. A single-flight action serialises on one executor or an `AtomicBoolean.compareAndSet`: two Workbench sessions invoke it on two dispatcher threads (`types/actions.md` § 2).
- **Slot-API traps** `[ev: retro n4-course-slots-components-contracts Δ5]` `[ev: corpus B1231 §1231.6]`: test existence with `getSlot(name) != null` — `get(name)` returns null when absent but THROWS when the name is an action or topic (the javadoc says `NoSuchSlotException`, docSource 4.14.0.162 `javax/baja/sys/BComplex.java:686-697`; the 4.14.0.162 code casts the slot to `Property`, vineflower `com/tridium/sys/schema/ComplexSlotMap.java:371-373`, so the throw is a `ClassCastException` `[INFER]` not executed); `removeAll()` removes every non-frozen property (vineflower baja 4.14.0.162 `javax/baja/sys/BComponent.java:491-499`), which includes dynamic links, `wsAnnotation` and runtime-added children, so never call it on a component a user has wired.
- **Mutual exclusion: never on the component's own lock** `[ev: retro n4-course-threading-jobs-doctrine Δ4]` `[ev: corpus B1238 §1238.7]`: no `synchronized` method and no `synchronized (this)` in a `B*` class. The framework locks the same object — every property set takes `synchronized (this.instance)` (vineflower baja 4.14.0.162 `ComplexSlotMap.java:740`) and `BComponent` has synchronized methods (`BComponent.java:678,756`) — so holding it while waiting on another thread can deadlock. Lock a `private final Object`, prefer `Atomic*`, never nest locks, keep the block small. Known violator: ModuleB `BDashboardService` (course parity, C52). Check: `toolbelt/lint-intrinsic-lock.sh` (WARN, advisory: IL1 a `synchronized` method and IL2 `synchronized (this)` in a `B*` class, IL3 a nested `synchronized` block in any class, IL4 a blocking call — `Thread.sleep`, `Future.get()`, `join()`, a BQL `get`, a stream or HTTP call — made while the lock is held). `[ev: retro course-coverage Δ24]`
  Not documented by Tridium (`lint-intrinsic-lock`): the developer guide is silent on locking the component's own
  monitor; the rule rests on the framework source cited above.
- **Name every thread** `[ev: retro n4-course-threading-jobs-doctrine Δ5]`: `new Thread(r, "<module>-<purpose>")`; an executor gets a naming `ThreadFactory` (`Executors.new*Executor()` with no factory yields `pool-N-thread-M`, unreadable in a thread dump); a bounded executor or one worker, never a thread per invocation; long-running threads at lowered priority (course `Slides/9 Multithreaded Development.pdf` p21): `t.setPriority(t.getPriority() - 1)`, Tridium's own practice with no platform test, so keep it on every platform. The engine thread itself is guarded by the platform's engine watchdog: default policy Terminate after 1 minute without an engine cycle (a stack dump first), so a callback that blocks the engine for a minute takes the station down. `[ev: corpus B1420 §1420.10]` `[ev: corpus B1419 §1419.3]` `[ev: retro course-coverage Δ8]` Check: `toolbelt/lint-timers.sh` `thread-name` (WARN, advisory): `new Thread()` or `new Thread(r)` and an `Executors` factory with no `ThreadFactory`, in a `B*` class.
- **Callback thread map** — any field read on two of these threads is `volatile`, `Atomic*` or lock-guarded `[ev: retro n4-course-parity-observability-horizons Δ1]` `[ev: corpus B1238 §1238.2]`:

  | Callback | Thread (4.14) |
  |---|---|
  | `started()`, `descendantsStarted()`, `stationStarted()`, `atSteadyState()` | `main` (bootstrap) |
  | `stopped()`, `descendantsStopped()` | `Nre:Console` for a console `quit` or an Application Director stop (`com/tridium/sys/Console.java:41`); a platform reboot or rename stops the station on the platform service thread instead — do not assume a thread name in `stopped()` `[ev: corpus B1420 §1420.10]` `[ev: retro course-coverage Δ3]` |
  | `Clock` tickets, ASYNC actions, control-point execute, alarm/history extensions | `Nre:Engine` (`com/tridium/sys/engine/EngineManager.java:560`) |
  | `changed()`/`added()` from a Workbench edit, plain actions from Workbench | `Fox:Dispatcher:<hash>` of that session |
  | the same from a browser or servlet | a Jetty thread |
  | driver ping / poll / tuning | `Ping:<net>`, `Poll:<net>`, `Tuning:<net>` |

  Confirm on a target station with the course probe `BThreadLogger`: it logs the thread name from each callback
  `[ev: course Slide Code/slides/slides-rt/src/com/tridiumuniversity/slides/multithreadedDevelopment/BThreadLogger.java:112-182]`.
  The table above is code-derived, not read off a running station: a live run is still open
  (niagara-research B1238-G2).
  Names seen in an idle dump (`jcmd <pid> Thread.print`, `types/diagnostics.md` § 4.1; one run on one lab station,
  4.14.0.162, 119 threads; 4.15 not checked) `[CERT-live]` `[ev: corpus B1477]`: `Jetty:ThreadPool-<n>` (24 workers
  and 4 acceptors); `Schedule:Execution` (the worker of the schedule queue, seen parked in
  `com.tridium.schedule.ExecutionQueue.dequeue`); `Nre:Engine`, `Nre:Station`, `Nre:Console`, `Nre:Lease`,
  `Nre:ResourceManager`; `Foxs:Server`, `Fox:MulticastServer`, `Fox:FailsafeTimeout`; per network `Poll:<network>`,
  `Ping:<network>`, `Tuning:<network>`; `BacnetNetwork:CovWorker0` and `1`, `BacnetNetwork:worker`,
  `BacnetNetwork:writeWorker`; `Obix Worker`; `JobService:MonitorWorker`; `Poll:historyPolicies`; `Virtual:Cleanup0`
  to `2` and `Virtual:Threshold`. Not seen: no `Fox:Circuit:*` and no `Fox:Dispatcher*`, because no Workbench session
  was open, so the dump settles neither the `Fox:Dispatcher:<hash>` of the table nor the `Fox:Circuit:` name that
  corpus B1470 expects for a Workbench edit; and no thread was inside a BOX or oBIX call, so the thread of `changed()`
  for a BOX write is still open (no session or call in flight).
- **Which thread runs `changed()` — by who set the slot** `[ev: corpus B1470 §1470.4]` `[ev: corpus B1477 §1477.5]`:
  `changed()` is a plain call on the thread that called `set`, so the answer depends on the channel. The Context column is
  what the callback can read: a null Context carries no user, and every permission check passes for it
  (`types/security.md` § 1.1).

  | Who set the slot | Thread that runs `changed()` on the target | Context |
  |---|---|---|
  | a link | the thread that set the source slot, whatever it is | null |
  | a timer (`Clock`) or an `ASYNC` action | `Nre:Engine` | null |
  | a proxy point a driver updated | that driver's thread (poll, COV) `[INFER]` | null |
  | a Workbench property edit | `Fox:Circuit:<session>` | the session's, with a user |
  | a Workbench action | `Fox:Dispatcher:<session>` | the session's, with a user |
  | a browser (BOX) set | a thread of the web server pool, named `Jetty:ThreadPool` in the code | the request's `BoxOp`, with a user |
  | an oBIX PUT | the same web pool | the `BUser` |
  | a servlet in your module | the pool thread that serves the request | the `WebOp` if the servlet passes it, else none |

  Rows for the Fox, BOX and oBIX channels are code paths, not observed: the thread names exist in an idle dump of one lab
  station (4.14.0.162), and no dump or log was taken while a BOX or Fox write was in flight (gap B1470-G3). Consequences:
  a slow `changed()` blocks whoever called, which for a browser or servlet write is a pool thread holding that user's
  HTTP request, and for a link is the thread of the source `[INFER]` (a mounted-station lab run is the open check); fields
  shared by `changed()` and a timer action need their own protection; and `cx.getUser()` in `changed()` can be null, so
  `cx == null` does not mean "internal". Cheapest correct shape: react by invoking one hidden `ASYNC` action and read the
  current slots inside it (`types/actions.md` § 2). The unit test that runs one thread does not exercise any of this.
  `[ev: code ComponentSlotMap.java:705-711]` `[ev: code BComponentSpaceSessionHandler.java:763-771]`
  `[ev: code ObixUtils.java:558]` `[ev: code BJettyWebServer.java:513-515]`
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/execution.txt:44,46` (an action runs "on the callers
  thread"; the engine thread serves timer callbacks and async actions). Not documented by Tridium: which thread runs
  `changed()` for each channel.
- **Timer callbacks are `HIDDEN|ASYNC` actions; cancel-before-reschedule; cancel+null every ticket in `stopped()`.**
- **Flags**: `TRANSIENT` runtime state · `READONLY` computed outputs (pair both for live outputs) · `SUMMARY`/`OPERATOR` tunables · `DEFAULT_ON_CLONE` for calc state (so a cloned room/evaporator doesn't inherit stale numbers; a copy/paste resets these slots and then runs `started()`, so an id slot flagged so — the course's component UUID — is new on every paste: never key persisted state on a pasted component's id `[ev: corpus B1417 §1417.3 o]` `[ev: retro course-coverage Δ12]`) · `REMOVE_ON_CLONE` for dynamic result slots (discarded by `newCopy()` on clone/export/import — use for runtime-populated search results, learn entries, and transient state bags that must NOT replicate to a copy) `[ev: corpus B4 §4.3.3]` · `ASYNC` timer actions · `FAN_IN` multi-link inputs. Every flag and its letter: § Slots — flags.
  - **TRANSIENT trap:** never combine `TRANSIENT` with `OPERATOR` on the same slot — `TRANSIENT` means not persisted to the `.bog`; `OPERATOR` means operator-writable config. The operator sets a setpoint, the station restarts, the setpoint silently reverts to default. `verify-module.sh --src` WARN: `transient-operator`. `[ev: corpus B755 §755.5, B4 §4.1.2]`
- **`getSlotFacets` projection** of a `facets` config slot onto outputs (units/precision once) + **range facets** on inputs, still clamp defensively in code.
- **Pure-logic split for reusable formulas** (like `RoomControl.decideCall`) — the only part that gets real unit tests; everyday logic stays inline.
- **GOTCHA**: the framework's catch only logs — it does not keep your state consistent: an exception from `changed()` is caught and its stack trace printed (vineflower baja 4.14.0.162 `com/tridium/sys/schema/ComponentSlotMap.java:774`, `:822-823`), and a failed Clock-ticket action is logged SEVERE `Action failed` (`com/tridium/sys/engine/EngineUtil.java:23-31`); the rest of the handler never runs. In your OWN `changed()`/timer handlers you MUST self-guard or one exception leaves half-updated state. (Our modules already do.)
- **Wrap every callback body and re-arm timers in `finally`:** `changed()`, timer callbacks, and lifecycle overrides are BARE — a thrown exception aborts the invocation and silently drops any `Clock.schedule` re-arm that follows. Pattern: `try { /* logic */ } catch (Throwable t) { logError("tick", t); } finally { rearmTick(); }` — the `finally` block guarantees the re-arm even on exception. A self-rescheduling timer that throws before re-arm stops for the rest of the session (the framework logs only the exception, GOTCHA above), causing the control to degrade to reactive-only. `[ev: retro module-hardening-reference-cards-deltas Δ8]`

### Wire-sheet live-view recipe `[ev: corpus B747 §747.2]`

Three authoring choices determine the wire-sheet rendering and together produce a live, color-coded flow debugger at no extra cost:

1. **`SUMMARY` flag on a slot → visible pin row** — `SlotBarGlyph` gates pin-row visibility on `Flags.isSummary()` (SUMMARY=8, `Flags.java:186`); a slot without SUMMARY is invisible on the wire sheet regardless of type. Curate SUMMARY on real I/O slots; do not set it on every internal state slot.
2. **Units + precision facets on that slot → formatted live value in the pin row** — `PropertyBarGlyph.updateValueString()` reads the slot's facets and renders the live value in the pin row with the configured units and decimal precision. Add units/precision facets to every numeric slot that appears as a pin (the `getSlotFacets` projection, covered in the Flags bullet above).
3. **`BStatus` on the slot's value → pin row tinted by status color** — the same `PropertyBarGlyph` tints the row by the status color (fault=red, stale=yellow, override=magenta) via `getShowStatusColors()`. Refresh is push-on-change (`WsController.handleComponentEvent → glyph.changed(slot)`, `WsController.java:544-574`) — no poll.

**Practical rule:** curate SUMMARY on every real I/O slot, add units facets to every numeric pin slot, set `BStatus` on every output. All three are already best-practice for independent reasons; together they make the wire sheet a live diagnostic surface for free.

Verify with METHODOLOGY.md + build-verify.md. TODO: deepen the `execute()` / `changed()` cycle timing and multi-stage coordination from further builds.

## Slots — flags

Every flag of `javax.baja.sys.Flags` in 4.15.6.20, with the letter that `Flags.encodeToString` writes. `[CERT-doc]`
Letters: `niagara-help/versions/4.15.6.20/source/baja/javax/baja/sys/Flags.java:183-203`.
Meanings: `niagara-help/versions/4.15.6.20/source/baja/javax/baja/sys/Flags.java:24-160`.
The table in that Javadoc prints `c` for `operator`; the code writes `o`.

| Name (`Flags.*`) | Letter | Meaning |
|---|---|---|
| `READONLY` | `r` | Users cannot write it |
| `TRANSIENT` | `t` | Not saved with the station |
| `HIDDEN` | `h` | Not shown to users; for Java code |
| `SUMMARY` | `s` | A primary property: table column, wire sheet pin |
| `ASYNC` | `a` | Action invocations are coalesced and run later on the engine thread |
| `NO_RUN` | `n` | Start and stop do not recurse into the property |
| `DEFAULT_ON_CLONE` | `d` | `newCopy()` resets it to the default; copy hints can change this |
| `CONFIRM_REQUIRED` | `c` | A user who invokes the action must confirm first |
| `OPERATOR` | `o` | Operator security level; clear means admin level. On a `BStruct` slot it covers every child |
| `EXECUTE_ON_CHANGE` | `x` | A change should execute the component (program objects and others use it) |
| `FAN_IN` | `f` | More than one link may target the property |
| `NO_AUDIT` | `A` | Changes and invocations are not audited |
| `COMPOSITE` | `p` | Set by the framework on a slot made by the composite feature |
| `REMOVE_ON_CLONE` | `R` | `newCopy()` removes the dynamic slot from the copy |
| `METADATA` | `m` | Marks a property as metadata of its parent, for queries |
| `LINK_TARGET` | `L` | A link targets the slot; the framework sets it, code never does |
| `NON_CRITICAL` | `N` | Changes are not recorded in the data recovery store; on a component, its direct properties too |
| `USER_DEFINED_1` | `1` | User defined; no meaning from the framework |
| `USER_DEFINED_2` | `2` | User defined; no meaning from the framework |
| `USER_DEFINED_3` | `3` | User defined; no meaning from the framework |
| `USER_DEFINED_4` | `4` | User defined; no meaning from the framework |

## Slots — BStatus producers `[ev: corpus B736 §736.2–736.4]`

**8-bit BStatus reference** (`javax.baja.status.BStatus` constants; ok = 0, no bits set) `[CERT]`
`organized/docSource/docSource-doc/extracted/baja/javax/baja/status/BStatus.java:702-716` (4.15.6.20: `:758-786`,
`[ev: corpus B1314 §1314.2]`). `tests/kit-api-pins.bats` KP1 pins this table to those constants.
[ev: retro devguide415-runtime-api-corrections Δ4] [ev: retro r8-t9e-status-links Δ1]

| Flag | Value |
|------|-------|
| `DISABLED` | 0x01 |
| `FAULT` | 0x02 |
| `DOWN` | 0x04 |
| `ALARM` | 0x08 |
| `STALE` | 0x10 |
| `OVERRIDDEN` | 0x20 |
| `NULL` | 0x40 |
| `UNACKED_ALARM` | 0x80 |

Typed factory family (`BStatus.java:51-140`) — build from bits with `BStatus.make(int bits)`, or flip one bit with
`makeFault(s, b)`, `makeDown(s, b)`, `makeAlarm(s, b)`, `makeNull(s, b)`, `makeStale(s, b)`, `makeOverridden(s, b)`,
`makeDisabled(s, b)` (`:98-134`). Never hand-type a mask from memory: use the named constants.

- **Set `makeOverridden(s, true)` on an output when it is forced by a HOA HAND or writable override** so the HMI and any subscriber can distinguish a forced value from an auto-computed one. The existing kit documents reading `OVERRIDDEN`; this is the producer side — the component applying the override must set the bit. `[ev: corpus B736 §736.4]`
- **Use `BStatus.makeNull(s, true)` when a sensor is absent or the computation is indeterminate** — write a NULL-status output, not a `0.0` with ok-status. A `0.0/ok` lie is a valid reading downstream; it can drive a false control decision (e.g. a 0 °C reading from a disconnected probe triggers unnecessary cooling). `[ev: corpus B736 §736.4]`
- **Gate control math on `isValid()`, not `isOk()`:** `isOk()` returns `false` whenever ANY status bit is set — including OVERRIDDEN and UNACKED_ALARM — so it drops control output even when the sensor value is numerically usable. `isValid()` returns `true` unless DISABLED, FAULT, DOWN, STALE or NULL is set — ALARM, OVERRIDDEN and UNACKED_ALARM pass (`BStatus.java:287-294`): the value is trustworthy for a control decision. Rule: use `isOk()` only for the strictest "no bits at all" check (e.g. a safety-latch gate); use `isValid()` as the control gate for all sensor reads and setpoint checks. Confusing the two silently drops control output on every manual HOA override — the fail-to-danger pattern B730/B650/B655 warns about. `[ev: retro module-hardening-reference-cards-deltas Δ2]`
- **`toolbelt/lint-status-validity.sh <src-root>` WARNs the two look-alikes of that gate:** a condition that tests
  `isFault()` and `isNull()` of one status and none of `isDown()`, `isStale()` or `isDisabled()` (a dead sensor keeps
  feeding its last number into control math; write `!getStatus().isValid()`), and a `getStatus().isOk()` (or `isOk()` on
  a `BStatus` local) whose result gates a value: assigned to `ok`, `valid` or `good`, or tested in an `if` that skips,
  continues or returns. `-rt` and `-ux` code only; an assertion is not judged; `// status-ok: <reason>` on the line
  above silences one row (a history sample judged by `isOk()` is a reason). [CERT-doc]
  `niagara-help/bajadoc/javax/baja/status/BStatus.html` (`isValid()`: "not disabled, fault, down, stale or null";
  `isOk()`: "true if the bits are equal to 0"). [ev: issue #1259] [ev: code BStatus.java:287-294,299]
- **A control decision never treats an invalid input as a number** `[ev: issue #1260]`: a read helper returns an explicit
  invalid marker (`Double.NaN`, an `Optional`, or the status itself), and each caller says what invalid means before it
  compares: hold the last good value, go to the safe state, or skip the step and surface a reason. `0.0` is not a safe
  default for a failed read: it is below every positive limit and above every negative one, and it carries no status (a
  failed temperature trips a low limit, a failed current never trips, a failed schedule output is written to every
  command linked to it). `isValid()` is false for disabled, fault, down, stale and null (`BStatus.java:287-294`); a
  comparison with NaN is false both ways, so a NaN input holds a staging decision where it is, and the caller must
  name that case. `toolbelt/lint-failed-read-default.sh <src-root>` WARNs a `return 0`, `0.0` or `0.0f` (or a ternary
  arm of it) in a branch for `== null`, `isFault()`, `isNull()`, `isDown()`, `isStale()`, `isDisabled()` or
  `!isValid()`, in a method that returns a number and reads a status value; the callers are not judged.
  `// failed-read-ok: <reason>` on the line above turns the row into an INFO row that prints the reason (a documented
  "unset" sentinel is one). Wire-sheet logic has its own null contract (fail-safe checklist LC4).
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/bql.txt:259-264` checks `isValid()` before adding a
  sample to the aggregate. Rejecting a silent zero fallback in a control helper is kit policy, not a BQL rule.
  `[ev: code BStatus.java:287-294]` `[ev: corpus B1107]` `[ev: corpus B1141]`

## Propagation — `propagateFlags` on custom components `[ev: corpus B738 §738.3]`

**Add a `propagateFlags` `BStatus` slot to custom control components** so operators choose which input status bits
reach `out`. kitControl declares it with slot flags `0` and default `BStatus.ok` on logic/math blocks, `BStatus.nullStatus`
on switches `[CERT]` `organized/docSource/docSource-doc/extracted/kitControl-rt/com/tridium/kitControl/logic/BLogic.java:108`,
`…/util/BSwitch.java:122`; a `SUMMARY|OPERATOR` slot is a kit choice that exposes it, not the framework's default.

Recipe (`BStatus` has no `and()`): `out.setStatus(BStatus.make(agg.getBits() & getPropagateFlags().getBits()))` — OR the
input bits into `agg`, then mask, exactly as `BLogic.java:160` and `BSwitch.java:318` do. A `BStatus.ok` mask blocks all
propagation; a mask with `FAULT` lets only the fault bit through. `tests/kit-api-pins.bats` KP2 keeps the old
`.and(` recipe out of the kit. [ev: retro devguide415-runtime-api-corrections Δ5] `[ev: corpus B1314 §1314.2]`

**kitControl status families** `[ev: corpus B1319 §1319.1]` [ev: retro devguide415-r2-runtime-contracts-formats Δ7]:
switches (Select, MuxSwitch, Switch, NumericSwitch) COPY the selected value and mask its status; logic/math (Hysteresis,
Limiter, math blocks) COMPUTE on the value and mask its status. Any null math input gives `nullStatus` + NaN; an
invalid selector HOLDS the last `out` with an `invalidSelect` facet (`BSwitch.java:284`). With the default mask
(`nullStatus` or `ok`) a faulted, down or stale probe yields an **OK-status** output carrying the bad value — set
`propagateFlags` to `fault,down,stale,disabled` on every block fed by a probe or proxy point (LC3/LC4 below).

**`kitControl:Hysteresis` and `kitControl:Limiter` are 4.15+** `[ev: corpus B1319 §1319.3 D3]` [ev: retro devguide415-r2-runtime-contracts-formats Δ8]:
both carry `@since Niagara 4.15` (`niagara-help/versions/4.15.6.20/source/kitControl-rt/…/logic/BHysteresis.java:35`, `…/math/BLimiter.java:36`).
Per-install jar check: present in `kitControl-rt.jar` 4.15.3.28 [deferred: unverifiable — no 4.15.3.28 install on this host, only the JACE runs it] and 4.15.6.20; absent from 4.3.58.18,
4.13.2.18 and 4.14.0.162. For a module or `.bog` that must run on 4.14 or earlier, build the latch from a
`boolean` field (§ Deadband latch-on-cross) or clamp in code. `clHVAC:Hysteresis` (Honeywell `cl.hvac`, in the
4.14.0.162 Optimizer install) is a different type. Behaviour: swapped limits (`inHigh < inLow`, `inMax < inMin`) set `out`
to `fault` with a lexicon `faultCause` (`BHysteresis.java:234-238`, `BLimiter.java:192-196`); the hysteresis latch is
a plain Java field (`previousOutput`, `:292`), so it restarts `false` after a station restart. Owed advisory: Go lint
G90 `since-version-type` (`ledger.d/2026-10-23-r8-u10-platform-templates.md`). [deferred: retro devguide415-r2-runtime-contracts-formats Δ8]

## RT control logic `[ev: corpus B805]`

- **§805.9 flowchart template** — design every rt component's internal logic as SEVEN layers: STATES (the phase machine: idle / running / fault / …), INPUTS (read all sensor slots, check `isValid()`, fail-safe on invalid), TIMERS (which `Clock.Ticket`s are active and their cancel points), CONTROL (the decision core — PID/deadband/staging), PROTECTIONS (limits that RAISE a latch, independent of control), OUTPUTS (what the component writes to actuator slots plus the fail-safe value on fault), FEEDBACK (status/health/alarm surface visible to the operator). Draw this template before writing any `execute()`. `[ev: corpus B805]`
- **§805.10 PID / loop anti-windup** — after every integration step clamp `errorSum` so the integral term `Kp·Ki·errorSum/60` stays within `[minOut, maxOut]` (B805 §805.1); a saturated accumulator causes overshoot on setpoint change and slow recovery. On a NaN or invalid input: fault the output, hold the last valid command (bumpless transfer: on re-enable pre-load the integrator to the last output so the first step after recovery does not spike). `[ev: corpus B805]`
- **Deadband latch-on-cross** — latch ON when the error exceeds the upper deadband threshold; latch OFF only when the error drops below the lower threshold. Never compare the raw error against a single threshold — that causes relay chatter (e.g. a `BTstat` compares `sp + diff/2` vs `sp − diff/2`). `[ev: corpus B805]`
- **`execute()` / `changed()` split (no-reentrancy invariant)** — `execute()` runs the algorithm every scan: reads input slots → computes into a local variable → writes output slots ONLY if the result changed. `changed()` dispatches on WHICH input or config slot changed; outputs MUST NOT appear in the `changed()` slot filter or the write→changed→execute loop forms. `[ev: corpus B805]`
- **`BLatch` is an edge D-latch only** — on the rising edge of its clock input it copies `in` to `out` (a sample-and-hold, with numeric/boolean/enum/string subclasses) and does NOT implement an SR latch or a protection-level interlock. A protection latch (e.g. "stay locked out until operator reset") is AUTHOR-BUILT: a `boolean` field + a `faultReset` OPERATOR action that clears it. `[ev: corpus B805]`
- **`[CERT-negative]` No ODE / matrix / state-space facility in stock Niagara** — Tridium ships no physics-step or differential-equation integrator; a `step()` model for physical systems is beyond stock. Implement as a pure-class finite-state machine and test it off-station. `[ev: corpus B805]`
- **Health / feedback surface (R15.2)** — every rt component MUST expose: (1) a `status` slot (`SUMMARY|READONLY`) reflecting the current phase (OK / FAULT / STALL), (2) a `lastError` string slot updated when a fault is latched, (3) a health flag or score visible to the operator. Set `status` on every state transition; **a silent FAIL with no status update is FORBIDDEN**. Route logic faults to the operator via `BAlarmSourceExt` on a control-point child (alarm/fault/unacked → `BAlarmRecord` → `BAlarmService.routeAlarm` → console → ack). `[ev: corpus B808]` `[ev: corpus B827]`
- **Restate a control-mode change in FIELD terms and confirm it with the field technician before coding it; keep a glossary of ambiguous client terms:** a requester's phrase can name a different mechanism than it sounds like — "low-pressure setpoint" (in Spanish, "setpoint de baja") meant the LOW-PRESSURE CUTOUT / pump-down trigger, not a tunable control setpoint, and one control phase was redefined three times (built, reverted, rebuilt) before the field technician described the sequence directly. Before coding, write the sequence as what each valve/compressor/solenoid does in each named state and get it confirmed by the person who will commission it, not only the requester; keep a short glossary in the feature doc (e.g. a pressure switch = the physical device, distinct from a soft cutout; pump-down = ends in an immediate stop that bypasses min-on). [ev: retro panccadia-commissioning-lessons Δ2]
- **Protection ownership** — the protection layer that RAISES a latch owns it: it sets the latch, holds the alarmed state, and waits for the operator reset. The SAFETY layer WATCHES (reads the latch) and does not raise. Never let two subsystems both write the same latch — that creates an un-auditable race. `[ev: corpus B805]`
- **One-unit coordinator = dead code:** `lint-inert-coordination.sh` WARNs on a singleton `units()` with queue state.

- **HOA precedence contract — every output with a Hand/Off/Auto slot needs an EXPLICIT precedence matrix, not an ad hoc `if` buried in the apply method:** enumerate the matrix up front — Hand/Off/Auto × every automatic mode that can also drive the same output (defrost, staged delays, stagger, sequencing, safety inhibits) — and implement the resolution as a PURE function (`resolveOutput(hoa, automaticModes...) -> command`) with JUnit covering every cell, not scattered `if(inDefrost) return;` early-outs across several methods. **Default recommendation:** manual Hand/Off dominates all automatic logic; safety inhibits (a protection latch, not a mere operational mode) are the only named exceptions, and each exception is called out explicitly in the module's doc comment and in `types/issues-and-gotchas.md` — never left implicit. See `types/logic-authoring.md` "Defrost has priority over HOA" for a documented case where an automatic mode (not strictly a safety inhibit) currently overrides HOA by design; that gap is exactly the kind an explicit matrix is meant to surface before an integrator has to work around it on the wire sheet. `[ev: retro panccadia-defrost-sequencing-hmi-reload-deltas Δ4]` `Source: ModuleA-rt as of 2026-09-23, the BEvaporatorUnit precedence comment ~1504, as the retro Evidence records. [ev: retro panccadia-defrost-sequencing-hmi-reload-deltas]`
  - **Field-workaround-as-requirements-signal:** an operator/integrator building kitControl `Equal`/`Not`/`And`/`Or` blocks on the wire sheet to defeat a module's own precedence rule is not "misuse" to route around — it is the field TELLING you the contract is wrong for this site. Capture it as a contract change (add the missing precedence case, or an explicit enable/disable slot), not as a support ticket to close. See `types/issues-and-gotchas.md` §J1.

## Protection anatomy `[ev: corpus B827]`

A protection is a latch (`freezeTripped`; or the CP-1 LP-floor shed, which is inline with NO named field — the silent case B824 flags) that OVERRIDES the normal command path. It has four tiers, and each
tier that exists must be VISIBLE — a protection that silently holds an output is indistinguishable from a broken relay
(`lint-silent-protection.sh`, `[ev: retro campaign9-silent-protection]`); the lint recognises BOTH patterns' surfaces — Pattern A: `BAlarmSourceExt` on a child control point; Pattern B: the B-adapter implementing `BIAlarmSource` + `newOffnormalAlarm`/`AlarmSupport`, identified via the `B<Pure>` naming pair. `[ev: retro campaign10-silent-protection-pattern-b]`):

**A console alarm alone is not a local surface.** A latch whose ONLY sink is a console alarm (Pattern A or B below) is invisible while the alarm console is unattended — also write a local `*Status`/`*Reason` `SUMMARY` slot the HMI shows. `lint-silent-protection.sh` emits an `ADVISORY … console-only:` row for such a trip (not a WARN; never armed by `--strict`). `[ev: retro alarm-console-design Δ3]`

1. **Setpoint + hysteresis** — the trip and the restart thresholds are two slots (`freezeSetpoint`/`freezeDiffStop`/`freezeDiffRestart`), never one. `[ev: corpus B821]`
2. **Latch** — a private boolean assigned in ONE pure function (`RoomControl.freezeTrip(...)`), tested without Baja.
3. **Override** — the latch wins over HOA/mode at the apply stage (`valveInhibited()`), and the override is logged once per edge.
4. **Alarm** — the latch is SURFACED as an alarm record, one per edge, using one of two patterns:

   - **Pattern A — child point + `BAlarmSourceExt`** (when the latch can be expressed as a boolean point): declare a frozen
     child `BBooleanPoint` on the unit, hang a `BAlarmSourceExt` with `BBooleanChangeOfStateAlgorithm(alarmValue=true)` on
     it, and write the point's `out` from the latch in the recompute. The ext owns the edge (raises on false→true, clears on
     true→false) — the module keeps NO alarm state. Legality: the ext's PARENT must be a `BControlPoint`
     (`BPointExtension.isParentLegal` :161-164, narrowed by `BAlarmSourceExt.isParentLegal` :1073-1078) and the ALGORITHM's
     grandparent must be a `BBooleanPoint` (`BBooleanChangeOfStateAlgorithm.isGrandparentLegal` :86-89), so the ext cannot sit
     on the unit itself. `[ev: corpus B827 §827.3]`

   - **Pattern B — `BIAlarmSource` + transient `AlarmSupport`** (when the source is not a point, or several trips share one
     source): the component implements `BIAlarmSource` (a VISIBLE `@NiagaraAction BBoolean ackAlarm(BAlarmRecord)` whose
     `doAckAlarm` delegates to `support.ackAlarm` — never hidden: the console must invoke it; `Flags.HIDDEN` makes an action
     invisible in Workbench and unreachable over oBIX), creates `new AlarmSupport(this, alarmClass)` in `started()`, and
     calls `newOffnormalAlarm(alarmData)` / `toNormal(...)` ONLY on the edge computed by a pure edge machine
     (`AlarmEdge.decide(trip, nowOffnormal, recoveredPastDeadband) → FIRE|CLEAR|NONE`) that is re-seeded from the CURRENT
     condition in `started()` (a restart never re-fires). `[ev: corpus B827 §827.4 §827.6]`

   Both route a `BAlarmRecord` with `sourceState = offnormal`; high/low is an `alarmData` key, never a sourceState. The
   dashboard's alarm strip selects `sourceState = 'offnormal' or 'fault'`. The live routing is HARNESS-ONLY (station);
   WSL tests pin the structure (child declared, ext + algorithm present, drive line in the recompute; `implements
   BIAlarmSource`, `new AlarmSupport(` in `started()`, `newOffnormalAlarm` inside the FIRE branch) and the pure edge machine
   (pinned by the C9 alarm REDs qa/c9-alarm-cr3, qa/c9-alarm-cp1). `[ev: corpus B827 §827.3 §827.4]`

**Auto-restarting protection — a protection that STOPS a unit and later restarts it on its own (e.g. a low-suction stop that also applies in HAND) needs the full anti-cycling set:** trip CONFIRMATION (the condition must hold for a delay, not one sample), a restart DIFFERENTIAL (restart threshold ≠ trip threshold — tier 1 above), and a MINIMUM restart delay. A continuously-INVALID sensor may release the latch only after the full delay, never on a single sample. Test it against a coupled plant model (the stop changes the measured variable) that bounds the number of starts per window — a per-sample unit test cannot show short-cycling. [ev: retro panccadia-persistent-config-hoa Δ6]

## Flag vs console alarm `[ev: corpus B34]`

The protection anatomy above says HOW to raise a console alarm (Pattern A/B); this section decides WHETHER a fault needs one and HOW MUCH. A fault exposed only as a status flag (`BStatusBoolean`) is visible to whoever is looking at that component or dashboard; a console alarm (`BAlarmRecord` routed by the alarm service) reaches a recipient and asks for acknowledgement. Decide PER FAULT, in the feature doc, before wiring:

| Question | Console alarm | Status flag only |
|---|---|---|
| Must an operator ACT now (equipment out, product at risk, a protection latched)? | yes | — |
| Informational / diagnostic (a sensor out of range with a safe fallback, a counter, a degraded-but-controlling state)? | — | yes |
| Does it need a record of who saw it and when? | yes (ack + history) | — |

For every fault that becomes a console alarm, record four decisions:

1. **Alarm class** — pick (or create) the `BAlarmClass` whose priority and routing match the urgency; never leave the service's `defaultAlarmClass` (the fallback when the source names none) by omission. Pattern B passes the class NAME to `new AlarmSupport(this, "<alarmClassName>")` `[ev: corpus B827]`.
2. **Recipient / routing** — the class must route to at least one recipient who can act at the hour it fires (console, email, mobile; a recipient's `timeRange` / `daysOfWeek` decide when it listens); an alarm with no recipient is a flag with extra steps. A recipient's `transitions` filter decides which transitions it is SENT — a recipient set to toOffnormal|toFault never hears the return to normal (set `routeAcks` if it must see acks); do not confuse it with the class's `ackRequired` (B34 G5).
3. **Acknowledgement policy** — `BAlarmClass.ackRequired` (transition bits; the default is toOffnormal|toFault|toNormal in both 4.14.0.162 and 4.15.6.20 — devguide source `alarm-rt/javax/baja/alarm/BAlarmClass.java:178`, vineflower 4.14.0.162 `BAlarmClass.java:115` — so a return to normal also needs an ack unless you clear that bit; an older "without toNormal" reading was wrong in both versions `[ev: retro r8-t9i-libs Δ1]`) says which transitions need an ack; a record that returns to normal before its ack stays open as "unack normal" (B34 G4). Separately decide whether the component's latch clears on return-to-normal or only on operator reset (`faultReset`, see "Latch a start/safety fault…" above).
4. **Nuisance control** — an on-delay (`timeDelay` on a `BAlarmSourceExt`: the condition must persist before the alarm fires) and `timeDelayToNormal` before it clears, a deadband/differential for return-to-normal (the out-of-range algorithm's `deadband`), and latch vs auto-clear, so a chattering input does not flood the console. `timeDelay` debounces offnormal only: the fault algorithm runs first with no delay (`BAlarmSourceExt.java:1634`, devguide source 4.15.6.20), so a flapping FAULT is not debounced by it. **A disabled or stale point is never evaluated** (`checkAlarms` returns at `:1462`), so a dead probe whose status goes stale never alarms through its ext: add a `StatusAlarmExt` or a module stale alarm for it. `[ev: corpus B1324 §1324.1 rows 1,3,6]` `[ev: retro devguide415-r2-control-alarms-schedules Δ1]` The service's `coalesceAlarms` folds an identical alarm repeated within ~1 s into one record; it is not a debounce and must not be combined with a vendor alarm-delay buffer (B34 G3).

An informational flag still gets a readable surface (status/reason slot, dashboard rendering) — "flag only" is never "invisible" (§ Protection anatomy, `lint-silent-protection.sh`). Conversely, a latched fault whose ONLY sink is a console alarm has no local surface when the console is unattended — pair it with a status/reason slot. [ev: retro alarm-console-design Δ1]

A module keeps NO alarm records for a flag it does not alarm itself (Pattern A or B above), so each flag the client
wants in the alarm database needs a station-side alarm point. The module docs list which flags are alarm-ready (slot,
the value that is in alarm) and give the recipe, which mcp-n4 runs as batches, each a dry run first and then
`dry_run=false` with the confirmation token: `n4_create_component` makes one boolean point per flag (a
`BBooleanPoint`, which the algorithm's grandparent rule requires), `n4_create_link` links each flag into its point,
`n4_add_alarm` (`kind=boolean_change_of_state`, `alarm_value`) puts the extension on every point, and
`n4_read_alarms` confirms the records. Thirteen points built by hand in one session is the cost of leaving it out.
`[ev: issue #866]` (retro R1 ΔB2)

## kitControl patterns — exemplar-backed

- **LC1 / Writable priority array (16-level arbitration):** `WritableSupport.onExecute` scans levels 1→16 first-valid-wins; relinquish-default = ordinal 17 (`BPriorityLevel.fallback`), used only when all 16 are null; only levels 1 and 8 raise `OVERRIDDEN`; to make a config slot oBIX-writable add a NEW slot + link, never re-type the existing point. [ev: corpus B536] Which level is driving a writable right now is the `activeLevel` facet on `out`'s status (`BStatus.ACTIVE_LEVEL`, vineflower baja 4.14.0.162 `BStatus.java:56`); overrides go through the `override`/`emergencyOverride`/`auto`/`emergencyAuto` actions; a timed override's end is the `overrideExpiration` slot and a `maxOverrideDuration` facet caps it (vineflower control-rt 4.14.0.162 `BBooleanWritable.java:177-186`, `WritableSupport.java:251-262`; levels 1 and 8 per devguide 4.15.6.20 `control.txt:28`). A `BBooleanWritable` already has anti-short-cycle: `minActiveTime`/`minInactiveTime` (both `BRelTime.make(0)` = off; vineflower control-rt 4.14.0.162 `BBooleanWritable.java:178-179`) hold the output at level 6 — set them instead of a hand-rolled timer. `[ev: retro devguide415-runtime-api-corrections Δ7]` `[ev: corpus B1314 §1314.1 rows 3-5]`
- **LC2 / BLoopPoint PID:** ramp = rate-limiter + ramp-aware anti-windup; `executeTime` clamped [100ms, 60s]; `direct` action = cooling, `reverse` = heating; `disableAction` triggers bumpless pre-load; recommended tuning: `kP = (maxOut − minOut) / throttlingRange`; PI is recommended, PID seldom justified. [ev: corpus B539]
  → For third-party math/control library selection (Apache Commons Math, EJML, ND4J, MiniPID, state-machine libs) and the engine-thread/BWorker rule for heavy math: see `types/math-control-libraries.md`.
- **LC3 / Multi-input null contract:** nulls are SKIPPED, not zeroed (`BQuadMath.nonNullCount`, `BAnd.nullOnInactive`); latch = rising-edge vs latch-action both-edges; `switch`/`select` invalid → hold + invalid facet; any null math input → `nullStatus` + NaN, otherwise the input bits are OR-ed and masked by `propagateFlags` (§ Propagation above). [ev: corpus B537] `[ev: corpus B1319 §1319.1]`
- **LC4 / Control-logic fail-safe checklist (the 6 unsafe-unless-configured defaults):** `disableAction=hold` freezes the last command; the default `propagateFlags` (`ok` on logic/math, `nullStatus` on switches) masks FAULT/DOWN/STALE, so a bad sensor drives the loop with an OK status; `rampTime=0` = no anti-slam; alarm-ext is no interlock (it never drives the output, though it owns the alarm/fault status bits, LC5); `999` sentinel is convention not framework; `clHVAC` strips Baja status. Operator recs: set `disableAction`/`Fallback` to safe posture, `propagateFlags=fault,down,stale,disabled` on blocks fed by probes, `rampTime>0`, emergency L1 for interlocks. [ev: corpus B543] [ev: retro devguide415-r2-runtime-contracts-formats Δ7]
  - **The field sees the first value 15 to 35 s after Station Started (40 s or more on NRIO); a module that needs a
    defined output earlier must rely on the device.** From code reading, not run on a station (gaps B1481-G1, G2); the
    time line and the eleven rules are in `types/logic-authoring.md` § Output across restart.
    `[ev: corpus B1481 §1481.8]`
- **LC5 / Point-extension chain (alarm + history):** `BAlarmSourceExt` → offnormal/fault algorithm (`BOutOfRange`/`FloatingLimit`/`TwoState`) + `AlarmService`; `BIntervalHistoryExt` (timer, default 15 min) vs `BCovHistoryExt` (COV `changeTolerance` deadband); alarm-ext NEVER writes the value or the priority array, but it is NOT status-neutral: it OWNS the ALARM, FAULT and UNACKED_ALARM bits of the point's `out` — on each update it clears them and ORs in its own (devguide source 4.15.6.20 `alarm-rt/javax/baja/alarm/ext/BAlarmSourceExt.java:1330-1331,1954`; vineflower alarm-rt 4.14.0.162 `NON_ALARM_BITS = -139`, same file `:222`). A FAULT that the point's own logic sets is replaced once an alarm ext sits on the point: signal a module fault through its own status/reason slot or the ext's fault algorithm, never by setting FAULT under an ext. [ev: corpus B552] `[ev: retro devguide415-runtime-api-corrections Δ6]` `[ev: corpus B1314 §1314.1 row 13]`
- **LC7 / Reuse kitControl before hand-rolling** (kitControl-rt 4.14.0.162 vineflower unless noted; 4.15.6.20 devguide source agrees where cited; 4.13 not verified) `[ev: retro devguide415-r2-control-alarms-schedules Δ5]` `[ev: corpus B1331]`:
  - **LeadLagRuntime / LeadLagCycles = equal-wear selection only.** One output at a time, rotated every `maxRuntime` (default 6 min, `hvac/BLeadLagRuntime.java:170`; raise it far above that for compressors); no staging and no min on/off — keep short-cycle protection elsewhere. Each used output needs a LINKED feedback input (`runtimeA..J` or `cycleCountA..J`) fed by a totalizer on the real equipment: an unlinked or running output counts as `Long.MAX_VALUE` (`getRuntimes`, `:594-601`) and `startOutput` takes the strictly lowest (`:695-704`), so with no links output A wins every time. Cycles and Runtime differ only in that input. `[ev: retro devguide415-r3-packaging-extension-control Δ3]` `[ev: corpus B1351 §1351.2]`
  - **SequenceLinear / SequenceBinary** for non-critical staging of 2-10 loads from 0-100: one symmetric stage `delay` (1 s, kitControl `com/tridium/kitControl/hvac/BSequence.java:155`), and stages restart from 0 on start (corpus B1331 row 2).
  - **InterstartDelayControl** staggers starts station-wide (inrush). Its min on/off is the inherited `BBooleanWritable` `minActiveTime`/`minInactiveTime` (`BInterstartDelayControl extends BBooleanWritable`, `BInterstartDelayControl.java:35`), off by default: set both on every staged compressor. `[ev: retro devguide415-r3-packaging-extension-control Δ4]` `[ev: corpus B1351 §1351.1]`
  - **Timers are TRANSIENT.** `BooleanDelay` `out`/`outNot` carry TRANSIENT (flags 74, `timer/BBooleanDelay.java:82-83`) and `lastInput` is a plain field (`:88`), so a boot with In=true re-runs the on-delay and a min-off cannot survive a restart; `Counter.out` persists (flags 8, `util/BCounter.java:63`). `[ev: retro devguide415-r2-control-alarms-schedules Δ6]`
  - **A latch is no memory across a restart.** `out` of the four latches and `clock` are TRANSIENT
    (`util/BBooleanLatch.java:70`, `util/BLatch.java:91`) and the edge memory is two plain fields
    (`util/BLatch.java:191-192`), so after a restart `out` is the type default with status ok, and a reader cannot tell
    "never latched" from "latched false" [INFER]. Keep a trip, a lockout or a mode in a slot that is saved (a writable,
    a `Counter`, a non-TRANSIENT slot of the module) [INFER], never in a latch. `[ev: corpus B1478 §1478.2]`
  - **An edge detector fires again when its input is true after a start.** Its edge memory is a plain field that
    starts false: `OneShot.lastInput`
    (`com/tridium/kitControl/timer/BOneShot.java:266-285`, `:354`), the four `last*` fields of `Counter`
    (`util/BCounter.java:346-355`, `:409-412`; its `started()` is empty, `:294-297`) and the latch's `lastClock`
    (`util/BLatch.java:155-159`). A stale input is skipped (`BOneShot.java:272-273`), so the first valid true is a
    rising edge [INFER]: a Counter counts one more on top of its saved count, a OneShot fires a new full pulse, a
    latch latches again. Do not wire one straight to a command that must not repeat (a reset, a start pulse, an "add
    one"). Links push the source value once at activation, before `started()` `[ev: corpus B1416 §1416.1]`. Not run
    on a station (gap B1478-G1). `[ev: corpus B1478 §1478.3]`
  - **A `DiscreteTotalizerExt` adds one change of state per restart** with the equipment running: `lastActive` is a
    field that starts false (`control-rt javax/baja/control/ext/BDiscreteTotalizerExt.java:845`), so the first valid
    active reading counts (`:750-772`). The outage itself is never added to the run time or the total [INFER]. Not
    run on a station (gap B1478-G1). `[ev: corpus B1478 §1478.4]`
  - **LoopPoint restarts from 0 with an empty integral.** `errorSum`, `lastError` and `pidOutput` are plain fields
    (`BLoopPoint.java:1216-1225`) and `onExecute` copies `pidOutput` to `out` (`:851-860`): `out` is 0 until the first
    calculation, one `executeTime` later [INFER]. Set Ramp Time when a jump at start would hurt. 4.15.6.20 has the same
    text except `resetIntegral` (zeroes the integral; 4.14.0.162 sets the Max or Min output); every line number of these
    rows is 4.14.0.162 and shifts in 4.15.6.20. `[ev: corpus B1478 §1478.1]`
  - **`setMinInactiveTimeOnStart` is the one built-in minimum off at start, and it is off by default.** `in6` (the
    hold) is TRANSIENT and `minTimer`, `wasActive` are fields
    (`control-rt javax/baja/control/BBooleanWritable.java:437`, `:1229-1230`), so a minimum on or off hold that was
    running is forgotten at a restart. Only when the slot is true
    (default false, `:837`) and `minInactiveTime` is above 0 does `started()` hold level 6 inactive for that time
    (`:1016-1036`). Set it, with `minInactiveTime`, on every compressor and pump writable. `[ev: corpus B1478 §1478.1]`
  - No lint checks a latch used as memory, a boot edge or a restart value yet; the design reads them by hand
    (`ORCHESTRATION.md` § 3.b item 11).
  - **LoopPoint ships inert:** `kP`=`kI`=`kD`=`bias`=0 (`BLoopPoint.java:119-122`), so a dropped loop outputs only the bias; it runs on its own `executeTime` ticket (500 ms, `:114`, `:340`), not on link changes (LC2). `[ev: retro devguide415-r2-control-alarms-schedules Δ7]`
  - **Tstat** has hysteresis but no lockout: pair it with a BooleanDelay or InterstartDelayControl. Totalizer, alarm and history extensions go only on point-based blocks (LoopPoint, InterstartDelayControl, Tstat), and an alarm ext that reads a totalizer sits BELOW it in slot order (4.15.6.20 guide, corpus B1331 rows 7-8). `[ev: retro devguide415-r2-control-alarms-schedules Δ8]`
- **LC8 / Alarm extension chooser + inhibit** (4.15.6.20 guide `Alarms/TypesOfAlarmExtensions-AFC63D65.txt:11-23` "based upon numeric alarm high and low limits.") `[ev: retro devguide415-r2-control-alarms-schedules Δ2]` `[ev: corpus B1324]`: compressor fail-to-run → `BooleanCommandFailureAlarmExt` on the BooleanWritable (command vs sensed); run-hours service → `ElapsedActiveTimeAlarmExt` with a `DiscreteTotalizerExt` on the same point; temperatures → `OutOfRangeAlarmExt` (fixed limits) or `FloatLimitAlarmExt` (setpoint ± differential). Link `alarmInhibit` (a linkable `BStatusBoolean`, vineflower alarm-rt 4.14.0.162 `BAlarmSourceExt.java:186`) from defrost-active or compressor-off so an expected excursion does not alarm; `inhibitTime` holds the inhibit after release (guide `Alarms/alarm-AlarmSourceExt.txt:17-18` "true prevents all alarm generation due to any"). Write alarm texts against the record (`%alarmData.presentValue%`), not `%parent.out%`: the text is stored as BFormat and resolved when the record is read (corpus B1324 row 5).
- **LC9 / The toNormal transition rewrites `msgText`: keep an event value in a persisted slot** `[ev: retro alarm-msgtext-tonormal Δ1]`. The return to normal creates no new record: `BAlarmDatabase.toNormal` and `AlarmSupport`'s to-normal transition mutate the SAME record and merge the normal facets over its `alarmData` (`BFacets.make(orig, toAdd)`: a key in both takes the new value, a key only in the old record stays). `BAlarmSourceExt` (Pattern A) puts `msgText` = `toNormalText` on every normal transition, so with the default empty `toNormalText` the record kept after normalization reads `msgText=` empty, and `presentValue` becomes the normal-time reading; `AlarmSupport` (Pattern B, `BAlarmSourceInfo.makeAlarmData`) writes `msgText` only when the state's text is non-empty. Texts are stored raw and resolved against the RECORD when read (LC8), so a `%parent...%` path to a source slot never resolves and nothing captures the value at event time. Source: niagara-help source 4.14.0.162 `alarm-rt/javax/baja/alarm/BAlarmDatabase.java:271`, `AlarmSupport.java:491`, `ext/BAlarmSourceExt.java:1621,1637`, `BAlarmSourceInfo.java:420-430`, `baja/javax/baja/sys/BFacets.java:665-690`; guide `User/BFormatAlarmExtensionExample-8FD6BF0E.txt:71` "All the alarm text properties are relative to the alarm record component". Live (client A, 4.15.3.28): an over-amps alarm whose `toOffnormalText` quoted the source's amps slot kept `msgText=` empty after normalizing while the 1-minute history showed about 23 A; 4.15 was not read in source [INFER: same code path]. A value that must outlive the event (peak amps, the trip reading):
  1. lives in a persisted `SUMMARY | READONLY` slot the module writes itself, seeded from the first confirmed sample of the event and updated while it lasts;
  2. is reset only by the operator's acknowledge (the module's ack/reset action), never by the normal transition;
  3. a spike shorter than the alarm `timeDelay` never latches, so it leaves no value: say so in the HMI and the operator docs;
  4. reaches BOTH texts: Pattern B passes it as its own `alarmData` key to `newOffnormalAlarm(alarmData)` and again to `toNormal(newFacets, cx)`, and `toOffnormalText` and `toNormalText` both quote `%alarmData.<key>%`; Pattern A texts cannot read a source slot, so the HMI and a history read the slot, and `toNormalText` is set (never left empty) so the kept record does not end blank. Copying the value into the ext's `metaData` facets (copied into `alarmData` on each transition, `BAlarmSourceExt.java:1612-1617`) is [INFER], not proven live.
- **LC9a / The alarm carries the peak of the event, not the value at alarm time** `[ev: issue #868]`
  A module-side max tracker fixes it. An alarm raised on the edge (Pattern B, `newOffnormalAlarm(alarmData)`) carries
  the sample that confirmed the trip: an over-amps alarm that trips at 12 A and peaks at 30 A reads 12 A, and the
  operator who asked for "the 30 A spike stays registered" finds nothing. The edge machine and the alarm source cannot
  know the peak when the alarm is raised, so the module tracks it and publishes it twice, through the same `alarmData`
  key (an own key such as `peakAmps`, never `presentValue`; units and rounding fixed in the design):
  1. **Track while offnormal.** The pure control class holds one running max per event. The FIRE edge starts it from
     the confirming sample (`peak = sample`), every later cycle while the condition is offnormal does `peak =
     max(peak, sample)`, and the FIRE branch puts the current `peak` in the key of `newOffnormalAlarm(alarmData)`
     (the peak so far).
  2. **Update it on return to normal.** The CLEAR edge takes the last sample into the max and passes the final
     `peak` as the same key in the facets of `toNormal(newFacets, cx)`: the normal facets merge over the SAME record
     (LC9), so the key takes the new value and the record kept in the alarm database ends with the peak of the
     event, the 12 A written at alarm time replaced by 30 A. `toNormalText` quotes `%alarmData.peakAmps%` (LC9 item
     4); `toOffnormalText` shows the peak so far, so word it that way.
  3. **Reset on normal, after the publish.** Only once `toNormal` has carried the peak is the tracker cleared
     (unset, not 0, so a sensor reading of 0 is not mistaken for "no event"); the next FIRE starts a new record and
     a new max. The record keeps the value, so nothing waits for the acknowledge. If the HMI shows a latched value
     too, that is the persisted slot of LC9, reset by the acknowledge: say in the design which of the two a reader
     sees.
  4. **A restart inside an event loses an in-memory tracker.** `started()` re-seeds the edge machine from the
     CURRENT condition and does not re-fire (Pattern B above), so the CLEAR edge would publish only the max since
     the restart. To keep the true peak across a restart, hold the tracker in a persisted slot and seed it before
     the first cycle (LC10).
  5. **The peak is the max of the samples the cycle sees:** a spike between two cycles, or shorter than the alarm
     `timeDelay`, is not in it (LC9 item 3); state the sample period in the operator docs.

  Test (Baja-free, on the pure class): feed 12, 30, 18 A and then normal; assert FIRE carries 12, CLEAR carries 30
  and the tracker is unset afterwards, and that a second event starting at 15 A carries 15, not 30. Replacing `max`
  by "last sample" must turn the CLEAR assertion red. The key at CLEAR must be spelled as the key at FIRE: another
  spelling leaves two keys in the record. Pattern A (an alarm extension) cannot do this: its texts read no source
  slot (LC9), so the recipe is Pattern B's.
- **LC10 / Seed persisted state before the first control cycle, not only at `atSteadyState()`** `[ev: retro lc10-boot-seed Δ1]`. A component runs, and its links propagate, from the Component Start phase on; `atSteadyState()` comes seconds later, when the steady-state timer expires (`niagara-help/versions/4.15.6.20/devguide-clean/station.txt:26` "all active links continue propagation", `niagara-help/versions/4.15.6.20/devguide-clean/station.txt:30` "waits a few seconds, then invokes the BComponent.atSteadyState() callback"; `niagara-help/versions/4.15.6.20/source/baja/javax/baja/sys/BComponent.java:296-306`: links resolve, then `started()`, then "the execution engine works its magic through link and timer execution"). So `changed()` can run a control cycle in that window with `isRunning()` already true. The slots already hold their `config.bog` values then (the Load phase decodes the bog before any start, `niagara-help/versions/4.15.6.20/devguide-clean/station.txt:20`), but an in-memory model (a pure control class, a plain field) starts at its defaults. A module that keeps persisted state there (latch, lockout, counter, accumulator, run hours, rotation index, a "last" value or revision) and loads it from the slots only in `atSteadyState()` publishes the defaults over the slots in a pre-steady cycle; the seed then reads those defaults back, and the record is lost. Live (client A): a compressor control module wrote `false`/0 over its persisted auto-lockout and over-amperage latches this way, so a locked compressor could come back unlocked after a restart; the fixed build kept all three latch slots through a lab stop-start. Rule:
  1. Every persisted group the cycle writes has an idempotent seed (a `seeded` flag); the cycle method calls it FIRST (`if (!seeded) seed();`), and `atSteadyState()`/`started()` keep calling it. List every non-`TRANSIENT` slot the cycle method writes and check that each one's seed runs before that write, not only the group that bit: in the same module the run hours, the rotation lead and the config revision were still written before their own seeds after the latch fix.
  2. Each publish of persisted state returns without writing while unseeded (`if (!seeded) return false;`), so a later call site cannot skip step 1.
  3. Or the cycle does not run before steady state at all, as kitControl's accumulating blocks do in `changed()`: `if( !Sys.atSteadyState() || !isRunning() ) return;` (`niagara-help/versions/4.15.6.20/source/kitControl-rt/com/tridium/kitControl/energy/BDegreeDays.java:439`, `niagara-help/versions/4.15.6.20/source/kitControl-rt/com/tridium/kitControl/energy/BSetpointOffset.java:515`). Pick one per component and say which in the design; outputs that must be driven during boot need step 1.
  4. A backup file merged at seed time does not cover the gap: a "restore only if newer than the slot" guard compares against a slot the pre-seed cycle has already reset.

  Test (source-structural, Baja-free, as the B-class cannot load off-station): read the adapter source as text, take the cycle method's body by brace matching, and assert the seed call's index is before the first `step(`, publish and persisted-slot setter; assert each publish body starts with the unseeded early return; assert the seed loads every persisted slot. Deleting the guard must turn the test red (the mutation check). Live restart check: on a lab station set the persisted state, save, stop and start; make an input of the cycle change during boot (a linked writable whose value differs from the target's saved value), and read the slots from before `Station Started` until after steady state: every read keeps the saved value. A boot with no input change never runs the pre-steady cycle and proves nothing.
- **LC11 / Arm boot output holds and seed derived "last valid" state before the first control cycle (extends LC10)** `[ev: retro lc11-boot-outputs Δ1]`. LC10 protects the persisted slots in the pre-steady window (Component Start to `atSteadyState()`, `niagara-help/versions/4.15.6.20/devguide-clean/station.txt:26`, `niagara-help/versions/4.15.6.20/devguide-clean/station.txt:30`); the same window also reaches the OUTPUTS and the change detection. Steady state exists so a station waits "a few seconds before the station should start sending control commands to external devices" (`niagara-help/versions/4.15.6.20/devguide-clean/station.txt:30`), yet a `changed()` → `execute()` cycle in that window computes and writes output commands. Live (client A, lab station, `powerOnDelay` 60 s, `minOff` 2 min): a compressor control module armed its power-on stagger and its min-off-across-restart seed only in `atSteadyState()`; an input that changed during boot ran a cycle first, so a compressor was commanded ON seconds after `Station Started`, forced OFF when the stagger armed at steady state, and ON again when it expired: an ON-OFF-ON cycle inside the minimum off time. The same module bumped its persisted staging-config revision on every restart (1 → 2 → 3 → 4 over three restarts), because the model's "last valid" config started at its defaults and the first cycle saw a change. Rule:
  1. **Boot holds are armed before the first cycle, not in `atSteadyState()`.** Every timed safety hold that must be in force at power-on (power-on stagger, minimum off time across a restart, anti-short-cycle, a start/interstart delay) has an idempotent arm step behind a flag (`if (!bootArmed) armBootHolds();`) that the cycle method calls FIRST, before computing or writing any command; `started()`/`atSteadyState()` keep calling it. The arm step sets state only (the hold flag, the restart timestamp `cmdSince[k] = now`, outputs commanded OFF); it does not call `Clock.schedule`, which throws before the station runs (§ Safety fail-modes & timers, the `Clock.schedule` guard). `atSteadyState()` then schedules the hold's ticket for the REMAINING time, measured from the arm instant (`max(delay - (now - armedAt), floor)`), so the hold is not shortened by the pre-steady window and not stretched by it either; say in the design which instant the hold counts from. kitControl's staging block arms the same way: `started()` resets its stage counters and forces every output off before the first `calculate()` (`niagara-help/versions/4.15.6.20/source/kitControl-rt/com/tridium/kitControl/hvac/BSequence.java:805-818`).
  2. **While a hold is in force the cycle writes OFF, never "unchanged".** The hold check sits before the first output setter in the cycle; output command slots are `TRANSIENT` (a cold start reads `false`, never a command saved in `config.bog` that the links propagate from Component Start).
  3. **Derived "last valid" state is seeded from the persisted slots before the first cycle.** Any in-memory value the cycle compares against the slots to detect a change (the last accepted config, a previous selection mode, a "last applied" setpoint, a last revision) is part of LC10's seed: set it from the persisted slots in the same seed step, before the comparison can run. Otherwise the first cycle after every restart sees a change, bumps the revision, writes a backup or restarts a timer: the revision stops meaning "config changed" and a revision-gated restore (§ Restart & persistence, the four proofs) compares against a value no operator wrote.
  4. Option LC10.3 (skip the whole cycle before steady state, `niagara-help/versions/4.15.6.20/source/kitControl-rt/com/tridium/kitControl/energy/BDegreeDays.java:439`) also covers 1-3, provided every output is `TRANSIENT` and so reads OFF until the first steady-state cycle; a module that must drive outputs during boot needs 1-3.
  5. 5. **An edge memory is derived state too.** A boolean field that remembers the last input for `x && !lastX` starts
     false, so with the input already true the first execution sees an edge that never happened (Tridium's `BCounter`,
     `BOneShot` and `BLatch` do this: `BCounter.java:294-297`, `:352-359`; links propagate before `started()`,
     `EngineManager.java:74-90`). Seed the field at start or state in the design that the edge is wanted.
     `toolbelt/lint-edge-seed.sh` WARNs the field that no `started()`, `descendantsStarted()` or `atSteadyState()`
     assigns (an edge kept in a helper object or two calls away is not seen). `[ev: corpus B1478 §1478.3]`
     `[ev: issue #1243]`
     `[ev: code kitControl-rt/com/tridium/kitControl/util/BCounter.java:294-297; code com/tridium/sys/engine/EngineManager.java:74-90]`
  5. **A refusal sits before any shared resource is taken, and a hold flag is false in the boot window.** Two traps
     in "refuse while held" `[ev: issue #988]`. (a) A hold flag set only in
     `atSteadyState()` (a `startingUp` flag, say) is still false from Component Start to steady state, so a check on
     it does not cover the boot window: arm it with item 1, before the first cycle. (b) Put the refusal before the
     caller takes the shared resource (a token, a lock, a slot that other components wait for), not in the callee
     that runs after the caller has committed: the caller has then already taken the resource and a refusal in the
     callee leaves it held or half-used. Test: with the hold armed, the caller must leave the shared resource
     untouched.

  Test (source-structural, the LC10 method): take the cycle method's body by brace matching and assert the boot-arm call and the hold check come before the first output setter (`setCondenser`, `set<Output>`, `.setValue(`) and before the first `step(`; assert `atSteadyState()` does not set the hold flag outside the arm step (a second arming site is how the hold drifts back to steady state); assert the arm step sets the restart timestamps; assert the seed step assigns every "last valid" field the cycle compares; assert every output slot's flags contain `Flags.TRANSIENT`. Removing the arm call from the cycle, or the "last valid" assignment from the seed, must turn the test red. A pure test of the control class covers the rest: a first `step()` with the hold armed commands every output OFF, and a first `step()` after a seed with an unchanged config does not bump the revision. Live check: the lab restart proof in `build-verify.md` § Lab restart proof (LP1).
- **LC6 / Scheduler seam DI:** instead of calling `Clock.schedule` directly in the arming method, inject a tiny interface `interface Sched { Object at(long delayMs); void cancel(Object t); }` — production wires a `Clock`-backed impl; a test wires a fake that records `at(delayMs)` calls. This makes "which path arms, with what delay, cancel-before-reschedule" unit-testable without a station. [ev: corpus B743 §743.3]

See also: `docs/how-to-create-an-n4-module.md` (end-to-end module build); corpus **B729** (timer lifecycle: started/atSteadyState/clockChanged) + **B730** (rt idioms catalog).

→ For framework-extension authoring (SPIs, ORD schemes, point extensions, containers, queries, templates, jobs, watchdogs, action protection, minimal module): see `types/logic-authoring.md`.
- **A companion boolean/int flag set in the same method body as `Clock.schedule*` MUST be cleared in `stopped()` or `started()`, not only in the expiry handler:** if `stopped()` returns without clearing the flag, a disable→enable cycle (same object, no new instance) carries the stale `true` forward; the flag read after the re-arm is wrong. Cleared only in the expiry path does NOT count — clearing it in `stopped()` (or `started()`) is the only safe lifetime. [ev: corpus B801] [ev: corpus B812]
- **The same companion flag is orphaned by any OTHER path that cancels its ticket:** when a disable, mode change or re-sequencing cancels `T` while `F` is true, the expiry handler `do<Act>()` that clears `F` never runs, so `F` stays true until the next stop. Every method that cancels `T` must also assign `F` (itself, in a callee, or in every caller of a cancel helper), or the class must carry a self-heal (`if (T == null && F) F = false;`). `toolbelt/lint-timers.sh` reports it as an advisory `orphan-flag` WARN. [ev: corpus B801] [ev: corpus B812]
- **Off-engine work — Tridium's ladder, not a JDK-thread ban:** use `Clock.schedule`/`schedulePeriodically` for short timed callbacks and an existing `BWorker` or a `BSimpleJob` (`types/logic-authoring.md` § Background jobs) for long work; a named dedicated `Thread` or an `ExecutorService` is ALSO production-grade — the course's verdict on the dedicated thread, the executor and the `BWorker` is "Any of the latter three multithreading techniques will work well in a production environment". Creating and starting a thread is not denied; MODIFYING one is: `shutdown()`/`shutdownNow()` of an executor, `interrupt()`, `setPriority()` and `setDaemon()` need `RuntimePermission "modifyThread"`, which the `MANAGE_EXECUTION` permission group grants — request it under `<niagara-permission-groups type="station">` in `module-permissions.xml`. Without the grant the component starts its thread and runs, then FAILS AT STOP: my-module `BChiDashboardService` logged `failed to unschedule controlTick: access denied ("java.lang.RuntimePermission" "modifyThread")` at every service stop and its executor never shut down. Lifecycle: create the executor in `started()`, shut it down in `stopped()`, null-check it before use; name every thread (`new Thread(r, "<module>-<purpose>")`, or `ExecutorUtil.newSingleThreadBackgroundExecutor(name, keepAlive, unit)`, below). `toolbelt/lint-timers.sh` `jdk-thread` FAILs only a thread-modifying call in a module whose `module-permissions.xml` requests no `MANAGE_EXECUTION` (type station or all); using a JDK thread or executor gives no row. [ev: retro n4-course-threading-jobs-doctrine Δ2] [ev: retro n4-course-handson-services-history-threading Δ3] [ev: retro n4-course-threading-jobs-doctrine Δ1] [ev: retro n4-course-handson-services-history-threading Δ4] [ev: course Lab Instructions.txt:1675-1679,1749] [ev: devguide security/requestingPermissions.txt:272-283] [ev: corpus B800 §800.3] [ev: corpus B806]
- **Guard every scheduling body reachable from `changed()` or `started()` (directly or one level deep) with `isRunning()|atSteadyState()`:** `changed()` fires during `activateLinks` before the engine fully accepts `Clock.schedule`; without a guard the schedule call throws `NotRunningException` and the timer is silently skipped for the whole session (observed ×6 in client A logs). [ev: corpus B729 §729.4] [ev: retro campaign8-triage-console]
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/execution.txt:36` "The BComponent must be mounted and
  running in order to create a timer" (the `isRunning()` guard above); the `atSteadyState()` half is
  `niagara-help/versions/4.15.6.20/devguide-clean/station.txt:30`.
- **Off-engine blocking I/O — never on the engine thread:** when a `BComponent` needs direct hardware/device IO (not via `BLink`/proxy), run it off the engine thread (driver discovery and sync already run on their own threads — a Workbench freeze during discovery is not the engine thread). `BWorker` has NO `post(Runnable)` or `postAsync()` method: it is an abstract component that wraps a `Worker` — the subclass returns `getWorker()` (typically `new Worker(queue)` over a `javax.baja.util.Queue`) and adds its own enqueue method (Tridium's course worker names it `postAsync(Runnable)`: `if (!isRunning()) throw new NotRunningException(); queue.enqueue(r);`). The engine-side hand-off is an `ASYNC` action whose `post(Action, BValue, Context)` override enqueues `new Invocation(this, action, arg, cx)` on that worker. Without a `BWorker`, use `ExecutorUtil.newSingleThreadBackgroundExecutor(name, keepAlive, unit)` (a named single thread that exits when idle) and `ExecutorUtil.shutdown(svc)` in `stopped()` (it calls `shutdownNow()` after a 10 s wait, so `MANAGE_EXECUTION` applies, above); name pool threads with `ConcurrencyUtil.defaultThreadFactory(prefix)`. Deliver results back by setting a slot or invoking an action on the component. Cascade failure mode: a blocking engine callback stalls Jetty worker threads that call `.get()` on `BComponent` state, saturating the Jetty pool and producing HTTP 503 (503-cascade). [ev: retro devguide415-runtime-api-corrections Δ1] [ev: corpus B1304 §1304.3] [ev: corpus B1419 §1419.3] `[ev: corpus B730 §730.8, B730-G2]`
- **A lint pins the two names this card once taught wrongly:** `toolbelt/lint-nonexistent-api.sh` FAILs any use of the
  `BJobs` class (no such class; submit with `new BRunnableJob(...).submit(cx)`) and a `postAsync(` call on a `BWorker`
  (it declares only the abstract `getWorker()`). `postAsync(Runnable)` itself is real on `BNNetwork` and `BNDevice`,
  so the name alone is not a finding. `[CERT-doc]`
  `niagara-help/versions/4.15.6.20/bajadoc/javax/baja/util/BWorker.html`
  `[ev: code BWorker.java:81]` `[ev: code BNNetwork.java:154]` `[ev: issue #1558]`
- **Wrong APIs are data rows:** `lint-nonexistent-api` also reads `rules/common.tsv` (and `rules/<version>.tsv` when
  `N4LINT_TARGET_VERSION` starts with that version) in `go/internal/lint/rules/nonexistentapi`. It FAILs the removed
  `BICollection` and `BIList` (cast a BQL result to `BITable<BObject>`). A new wrong API is one tab-separated row
  (pattern, kind, message, evidence, severity) plus one golden case, with no Go change; a row with no `[ev: ...]` fails
  the tests. `[ev: issue #1576]` `[ev: corpus B1515]` `[ev: corpus B1310]`
- **Pooled worker, and which worker to use** `[ev: corpus B1238 §1238.6]`: `BThreadPoolWorker` is `abstract`,
  `extends BWorker`, has a `maxThreads` property (default 4) and runs the same `Worker.ITodo` work source (`Queue`,
  `CoalesceQueue`) on a pool `[CERT]`
  `organized/docSource/docSource-doc/extracted/baja/javax/baja/util/BThreadPoolWorker.java:29-30,45`,
  `Worker.java:178`, `Queue.java:15`, `CoalesceQueue.java:16-17`. Prefer an existing worker to writing one (course
  `[ev: course 9 Multithreaded Development.txt:164-198]`): an NDriver network already has a `BNWorker`, reached by
  `postAsync(Runnable)` (`types/driver-authoring.md` § 1.7) `[CERT]`
  `organized/ndriver/ndriver-rt/vineflower/com/tridium/ndriver/BNNetwork.java:72,86-88`. The transcript's "I2Do" is
  the deck's `ITodo`.

### Named executors — `ExecutorUtil` and `ConcurrencyUtil` `[ev: issue #1559]`

Niagara ships the helpers for a named executor in `javax.baja.util` (4.15.6.20 source, `since 4.1`). Create the
executor in `started()`, shut it down in `stopped()` before `super.stopped()`, and null-check it before use.

- **`ConcurrencyUtil.defaultThreadFactory(prefix)`** is the JDK default factory with `prefix-` put in front of each
  thread's name, so a thread dump says whose thread it is. A `Supplier<String>` form exists, and a null supplier gives
  the plain JDK factory. `[ev: code javax/baja/util/ConcurrencyUtil.java:28-47]`
- **`ExecutorUtil.newSingleThreadBackgroundExecutor(name, keepAlive, unit)`** is one thread that exits after
  `keepAlive` idle and is made again by the next task, so its thread id changes over time. Its queue is an
  **unbounded** `LinkedBlockingQueue`: a producer that outruns a blocked task grows the heap, the failure
  `lint-unbounded-queue` names for `new Queue()`. Use it when the producer is bounded by construction (one operator
  action at a time); otherwise build the executor over an `ArrayBlockingQueue` with `ConcurrencyUtil` for the name.
  `[ev: code javax/baja/util/ExecutorUtil.java:70-100]`
- **`ExecutorUtil.newSingleThreadBackgroundScheduledExecutor(name, keepAlive, unit[, isDaemon])`** is the scheduled
  form; the `isDaemon` overload is since 4.13. A short timed callback is still `Clock.schedule`; reach for this when
  the periodic work blocks. `[ev: code javax/baja/util/ExecutorUtil.java:102-165]`
- **`ExecutorUtil.shutdown(service)`** is `shutdown()`, a wait of up to 10 s, `shutdownNow()` and a wait of up to 10 s
  more, with the interrupt flag kept: up to **20 s inside `stopped()`**, a callback the devguide says "should be kept
  short". Tasks must end when interrupted, or the module uses a shorter bound (`templates/stopped-cleanup`).
  `[ev: code javax/baja/util/ExecutorUtil.java:33-67]`
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/execution.txt:24`
- **Permission:** `shutdown()` and `shutdownNow()` modify threads, so the module requests `MANAGE_EXECUTION`
  (§ Off-engine work above). `lint-timers` `jdk-thread` FAILs that call without the request and gives no row for
  holding an executor.

Template: `templates/named-executor/` (README, `BModuleAExporter`, a pure `BoundedExecutor` with a unit test and the
permission request). The thread-name format of `ExecutorUtil`'s own factory (`NamedThreadFactory`) is in no source this
kit holds, so no name format is stated for it. `[ev: issue #1559]`

## Liveness watchdog recipe `[ev: corpus B812]`

An independent monitor on the producer's `lastTick` is the layer Tridium does NOT ship; the author must build it. This is timer defense-in-depth layer 4 (see §Safety fail-modes & timers above).

- **Producer side:** add a `TRANSIENT|SUMMARY|READONLY` `BAbsTime` slot `lastTick` to the producing component; set it to `Clock.time()` on every real execution cycle (NOT in the liveness monitor — the monitor only reads it). TRANSIENT = resets to NULL on every restart, which is the intended behavior (a fresh restart is not a stall).
- **Monitor side:** a separate scheduled or alarm-monitor component reads `producer.getLastTick()` at a configured cadence; computes `stall = now − lastTick`; triggers a `BStatus` fault and a `BAlarmRecord` when `stall > max(1, N) × period` (recommended N = 3; floor `max(1,...)` prevents divide-by-zero). Use `BAbstractAlarmMonitor` as the scaffold (periodic check, configurable interval, alarm edge-latch).
- **Why separate:** the monitor cannot sit in the same component it watches — a stuck engine thread leaves the monitor stuck too. A second component on its own cadence (or a `BAbstractAlarmMonitor`) remains independent.
- **Do not wait on wall-clock timers** in a WSL test — inject the `Sched` interface (see LC6 above) or test the pure stall-detection math (stall threshold, floor) off-station.

## Ship a tag dictionary `[ev: corpus B814]` `[ev: corpus B1311 §1311.2 C1-C2]`

A module can tag every component of its types with semantic tags so NEQL queries, hierarchies and Haystack
tooling see them. **First check the licence:** the tags licence enables the first two dictionaries only
(`Dictionary.limit`, default 2) and Niagara's own `n` dictionary takes one; a third goes to fault and its tags
vanish (UG `Tagging/LicenseRequirements-474FC1B4.txt:7` "The tags license is required to use the", corpus B1329 §1329.1 row 1). Prefer direct tags or rules in an
existing dictionary (`hs`) unless the site licence allows another. `[ev: retro devguide415-r2-security-tags-analytics Δ5]`

**Recipe** (no method overrides — the dictionary is configured through its slots):

1. Subclass `BSmartTagDictionary` (`@NiagaraType`, nothing overridden).
2. Set its `namespace` String property, e.g. `angeles` (`BTagDictionary.java:303`); `BNamespace` is deprecated.
3. Define every tag in `tagDefinitions` (`BTagInfoList`, `BTagDictionary.java:578`); a rule may only use defined tags.
4. Add `BTagRule` children to `tagRules` (`BTagRuleList`, read by `getTagRules()`, `BSmartTagDictionary.java:85`):
   each has a `condition` and a `tagList` / `tagGroupList` / `relationList`. Prefer `ScopedTagRule` over a
   `HasAncestor` condition (faster).
5. Put the instance under `TagDictionaryService` (by hand at commissioning or in `serviceStarted()`).

All [CERT] docSource 4.14.0.162 `tagdictionary-rt/javax/baja/tagdictionary/`. `[ev: retro devguide415-nav-subscriptions-tags-ords Δ9]`

**Query:** a NEQL tag is `<namespace>:<key>` — `station:|slot:/|neql:angeles:room` (filter form); the
`select <tags> where <predicate>` form has no `*`, and projections are ignored (NEQL returns entities). NEQL takes `{facetName}` parameters from the
resolve Context (`BOrd.make("neql:childValue50 = {limit}").resolve(root, BFacets.make("limit", 50))`), the
injection-safe route where tags suffice (devguide `neql.txt:20,28-46,282-285`; `types/security.md` § 4).

**Operating facts:** tags are case-sensitive; the Implied Tags Index is off by default and both indexes and
hierarchy caches live on the heap (recreate after edits); verify with Spy "Tags Implied" (corpus B1329 §1329.1
rows 4-8). `[ev: retro devguide415-r2-security-tags-analytics Δ7]`

**Two lints read the rules and the reads** `[ev: issue #1325]`: `toolbelt/lint-tag-rule-condition.sh <src-root>` WARNs
a `BTagRule` (Java, or a `TagRule` element of a palette or XML file) with no condition (the condition defaults to
`BNever`, so the rule implies nothing, `BTagRule.java:51`), a `HasAncestor` or `HasRelation` condition in a rule that is
not a `ScopedTagRule`, and an `Or` of more than `--max-or` terms (default 6).

`toolbelt/lint-tags-hot-path.sh <src-root>` warns about `.tags().get(`, `.tags().contains(` and `.relations()`
in paths such as `changed()`, timer callbacks and loop bodies. **Preserve the lookup semantics:** a slot read
sees direct tags only. Use the Entity API when implied tags count too. Cache a result at startup only if it
stays valid or you refresh it when the inputs change.
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/entityModel.txt:114-124`

The warning identifies a call site, not a measured delay (B1488-G1). `BComponent` builds separate views for
tags and relations. With a dictionary service, a tag miss can reach a tag-group search that scans properties and
inbound relations. Not every read takes that path. [CERT] `javax/baja/sys/BComponent.java:201-224` (docSource).
Both checks are advisory. Comment the preceding line with `tag-rule-ok: <reason>` for a rule or
`// tags-hot-path-ok: <reason>` for a read. `[ev: corpus B1488 §1488.2]` `[ev: corpus B1488 §1488.3]`

**`hs` against `h4`: which dictionary the station runs** `[ev: corpus B1488 §1488.5]`: a query or a tag list written
for one does not carry to the other. The data files of both are identical in 4.14.0.162 and 4.15.6.20
`[ev: corpus B1488 §1488.8]`.

| Question | `hs` | `h4` |
|---|---|---|
| Is a `driver:Device` implied `equip`? | yes: every device is implied `hs:equip` (`tags.csv:77`) | no: `HS4toN4.json` has no `equip` rule |
| `siteRef` | implied only in the smart-relations variant of `hs` (point → equip → site; the equip needs its own `siteRef`) | an equip or space inherits `siteRef` from its parent (`BHaystack4SiteRelation.java:25-68`) |
| `equipRef` | implied only in the smart-relations variant of `hs` | implied with no variant to install `[ev: corpus B1488 §1488.7]` |

- **A direct tag hides an implied one of the same id:** `tags().get(id)` returns the direct value and never reads the
  implied one (`SmartTagSet.java:108-111`); a direct `hs:unit` stops following the point's `units` facet
  `[ev: corpus B1488 §1488.5]`.
- **Facet tags:** `h4:minVal`, `h4:maxVal` and `unit` come from the facets of a numeric point on both versions; with
  no facet the value is infinite or `BUnit.NULL` (`BMinValTag.java:25-37`, `BUnitTag.java:24-36`). `n:qudtUnit` (the
  QUDT name of the `units` facet; absent on a non-numeric point or one with no units) exists in 4.15.6.20 only:
  4.14.0.162 has no `BQudtUnitTag` and no such tag `[ev: corpus B1488 §1488.8]`.
- **`BBqlLibrary.getTag` for an absent tag:** Java `null` on 4.14.0.162, `BNull.NULL` on 4.15.6.20
  `[ev: corpus B1488 §1488.8]`.

**ExportTags copy, they do not proxy:** a `ComponentTag` replicates the tagged component under the Supervisor's
`NiagaraStation` as a copy; later edits in the source station do not reach it (4.15.6.20
`ExportTags/aComponentTags.txt:7-11` "The ComponentTag is an available “general purpose” export"). For live values on a Supervisor use proxy points (a `PointTag` or the
Niagara network), oBIX or the cloud path, never a `ComponentTag`. `[ev: retro devguide415-r2-security-tags-analytics Δ8]`

### Tags in code `[ev: retro devguide415-nav-subscriptions-tags-ords Δ10]`

- Direct tag: `comp.tags().set(Id.newId("angeles:room"), BMarker.MARKER)` — only `BIDataValue` values are taggable.
- `tags().contains(id)` sees implied tags; `get(slot)` does not.
- Relation: `comp.relations().add(Id.newId("angeles:feeds"), target, false)`; `BComponent.makeRelation` only builds
  the `BRelation` struct for tooling, it does not add it.
- `hierarchy:` ORDs resolve only in a client; station code uses `BHierarchyService.resolveHierarchyLevelElem`
  (`types/logic-authoring.md` § `hierarchy:` ORD).

Corpus B1311 §1311.1 rows 1-6, 13 (`javax/baja/tag/Tags.java:66-69,97` docSource, `BComponent.java:1794-1803`).

### Our-modules tag recipe (namespace `angeles`) `[ev: corpus B750 §750.2, B758 §758.5]`

- **Namespace:** `angeles`, set as the dictionary's `namespace` property; marker tags `room`, `evaporator`,
  `compressor`, `defrost` in `tagDefinitions`.
- **Rules:** one `BTagRule` per component TYPE (our components are well-typed; no folder-name keying).
- **Query:** `station:|slot:/|neql:angeles:room` reaches every cold-room component.
- **Licence:** ship it only where the site's tags licence has a free dictionary slot (above); otherwise tag directly.
- **Haystack equipment tags** `[ev: retro devguide415-r2-security-tags-analytics Δ6]`: tag the equipment component
  `hs:equip` and give it a direct `hs:siteRef` to the `hs:site` component. The implied `hs:equipRef` reaches only a
  `BControlPoint` under an `hs:equip` ancestor whose proxy ext is not `BNullProxyExt`, and never one that already has
  a direct `hs:equipRef` (vineflower haystack-rt 4.14.0.162 `BContainmentRelation.java:48-49`; 4.15.6.20
  `Tagging/haystack-EquipRelation.txt:11` "The smart EquipRef relation implies an hs:equipRef between"). So our logic and setpoint points (NullProxy writables) and our own
  non-point components need a DIRECT `hs:equipRef`; the implied `hs:siteRef` then follows point → equip → site
  (`Tagging/haystack-SiteRelation.txt:9` "The haystack module supports a smart site relation"). Check with Spy "Tags Implied" (corpus B1329 rows 2-3).
- **Deploy safety:** additive — no schema or containment change.
- **Design checklist for a module-shipped dictionary** `[ev: corpus B1488 §1488.2, §1488.7]`: (1) rule conditions
  decide on the component type; an id implied through `HasAncestor`, `HasRelation` or a direct tag is never put in
  `Indexed Tags`, and only type-derived ids are (the help's list, `ImpliedTagsIndexTagging-877CAF5A.txt:31-65`);
  (2) a Spy "Tags Implied" check on one point; (3) the licence slot (above); (4) after any change to rules,
  dictionaries, types or ancestors, run Invalidate All Implied Tags Indexes: no station change invalidates the
  implied-tag index.

## BQL function reference card `[ev: corpus B1108]`

Three function families are available in BQL expressions. Resolution is reflective — names are not greppable from source; this card is the lookup surface.

**5 aggregate functions** (defined as `Type[]` fields on `BBqlLibrary`, vineflower bql-rt 4.14.0.162 `BBqlLibrary.java:22-26`):
`count`, `sum`, `avg`, `min`, `max`

**7 expression scalar functions** (public static methods on `BBqlLibrary`, `:32-77`; the first Java parameter is the implicit target row, so BQL passes only the rest):
`slotExists`, `propertyExists`, `substr`, `lower`, `upper`, `hasTag`, `getTag`

**24 `BBqlTime` library functions** (reserved keywords such as `CURRENT_DATE`, or `bqltime.<name>`; a range goes on the right of `IN`, e.g. `where timestamp in last7days`; `BBqlTime.java:22-207`, which also has the aliases `currenttime`, `currentdate`, `currenttimestamp`):
instants `now`, `current_date`, `current_time`, `current_timestamp`, `startofday`, `endofday`, `startofweek`, `endofweek`, `startofmonth`, `endofmonth`, `startofyear`, `endofyear`, `weekday`, `month`; ranges `today`, `yesterday`, `last24hours`, `last7days`, `lastweek`, `lastmonth`, `lastyear`, `weektodate`, `monthtodate`, `yeartodate`

**Adding a custom BQL function:**
1. Declare a `public static` method returning a `BObject` on a class that has a TypeSpec (your library class); its first parameter is the implicit target.
2. Nothing is registered: the parser resolves the method reflectively.
3. Call it in BQL as `<module>:<Type>.fn(args)` (e.g. `examples:Example.replace(name,'Numeric','num')`); the `::` token is never consumed in 4.14 (`compiler/ExprParser.java:390-403`, corpus B1237 §1237.6).

`[ev: retro module-hardening-reference-cards-deltas Δ3]`

## BFormat pattern reference `[ev: corpus B1112]`

`BFormat` is the display-name / annotation / history-label pattern language. Understand it before writing a format expression or processing user-supplied templates.

**Pattern syntax** (4.15.6.20 `javax.baja.util.BFormat`): plain text with scripts between `%` pairs; `%%` is a literal `%`. A script is one or more calls chained with `.`, each applied to the previous result. [ev: retro devguide415-runtime-api-corrections Δ9] [ev: retro devguide415-r2-runtime-contracts-formats Δ6] [ev: corpus B1317 §1317.3]
- `%displayName%`, `%parent.displayName%`, `%out.value%` — slot or reflected call, chained left to right
- `%a?b%` — `?` starts a FALLBACK SCRIPT, not a literal default: when `a` fails, `b` is evaluated (`%parent.value?lexicon(bajaui:dialog.error)%`); with no fallback a failed call prints `%err:<type>:<call>%`
- `%time()%` — `Clock.time()` as a `BAbsTime`; it takes NO argument, so chain a call to format it (`%time().toDateString%`). `%time(<fmt>)%` is not the special call — it goes to reflection and fails
- `%user()%` — the current user's name; the parentheses are required (`%user%` goes to reflection)
- `%lexicon(<module>:<key>)%` — lexicon text; `%decodeFromString(<module>:<type>:<escapedValue>)%` — a decoded value
- `.substring(i)` (from index `i`), `.substring(-n)` (the last `n` characters), `.substring(a,b)` (the range) — applied to the previous value's string, never given a slot argument: `%displayName.substring(0,8)%`
- `.escape(…)` / `.unescape(…)` — slot-path escaping or unescaping of the previous value's string

**Resolution order:** the special calls (`time()`, `user()`, `lexicon(…)`, `substring(…)`, `escape(…)`, `unescape(…)`, `decodeFromString(…)`) are recognized when the pattern is parsed. Any other call `foo` on a component resolves to its property `foo` FIRST (`getProperty(id)`, permission-checked, and the slot facets join the Context for the rest of the chain), then `getFoo(Context)`, `getFoo()`, `foo(Context)`, `foo()`, `get("foo")`, `getFormatValue("foo")`, and LAST a `BIFormatPropertyHandler`'s `getFormatPropertyByName("foo")`. A call that names a frozen ACTION (`doFoo`) is denied unless `FormatDenylist` excludes it. Nothing throws to the caller: a failure takes the `?` fallback or prints the `%err:…%` text.

`toolbelt/lint-bformat-call.sh` WARNs `%time(<arg>)%` and `%user%` in Java, lexicon, bog and palette files.

[CERT-doc] `niagara-help/versions/4.15.6.20/bajadoc-clean/javax/baja/util/BFormat.txt:11-17`: the special calls are
`time()` (the current time as an AbsTime) and `user()` (the current user's name), written with empty parentheses, and
a script that cannot be processed prints an error. Not documented by Tridium (`lint-bformat-call`): that the error
text is `%err:...%`.

**`FormatDenylist`:** N4 maintains a station-version-specific denylist that blocks known-dangerous reflection targets. The list limits the attack surface but does not eliminate it.

**SECURITY rule:** a `BFormat` pattern is reflective code execution. **NEVER construct a `BFormat` pattern from untrusted input** (user-supplied strings, BACnet device names, oBIX payloads). An attacker who controls the pattern string can traverse the component tree and read sensitive slots. Always author `BFormat` patterns at design time; treat them as code. `[ev: retro module-hardening-reference-cards-deltas Δ7]`
