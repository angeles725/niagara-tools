# Actions — `@NiagaraAction`, flags, threading, topics

How to author component actions correctly. The kit's slot docs cover properties well; this
doc is the missing companion for the ACTION side. Format per entry: what it is / how / gotcha.

---

## 1 · The `doX()` dispatch contract (the general law)

A `@NiagaraAction(name = "myAction")` generates a public *invoke wrapper* `myAction()` that
calls `invoke(myAction, arg, cx)`. The framework then dispatches to a **handler method you
write**, named `do` + Capitalized(action name):

```java-pseudo
@NiagaraAction(name = "tick", flags = Flags.HIDDEN)
public void tick() { invoke(tick, null, null); }   // GENERATED wrapper — do not hand-write
public void doTick(Context cx) { /* your logic */ }  // YOU write this — the handler: public, takes Context
```

The type introspector resolves the handler when the type loads: `do<Cap>()` / `do<Cap>(P)` first, and only if
that is missing `do<Cap>(Context)` / `do<Cap>(P, Context)`. The handler must be public, non-static and return
the wrapper's type. [CERT] `com/tridium/sys/schema/ComplexIntrospector.java:316-343` (4.14 decompile, corpus B1231 §1231.4)

**Gotcha — a wrong frozen handler is a type-load error, not a no-op:** a missing or mis-named `do` method fails
the type with `Missing action do method`; a non-public one with `Do action method must be public`; a different
return type with `Action method and do method have mismatched signature`. A frozen action is never a silent
no-op, and `toolbelt/lint-action-handler.sh` FAILs it before the station does. A DYNAMIC action (added at runtime)
has no `do` method: it runs the `BAction` handler value, `handler.invoke(instance, arg)`, so this load check does
not cover it. [CERT] `com/tridium/sys/schema/ComponentSlotMap.java:1340-1346` (4.14 vineflower)
[ev: retro n4-course-slots-components-contracts Δ1] [ev: corpus B1231 §1231.4]

**Declare ONE handler and take the `Context`** (Tridium's recommendation: the Context carries the invoking user,
needed for audit and per-user checks). If both `doX()` and `doX(Context)` exist, the no-Context one is found
first and the Context one never runs. `toolbelt/lint-action-handler.sh` WARNs that pair (G1) and FAILs an action
with no public `do<X>` of the action's return type, which the type refuses at load. `report-module` runs it on every
artifact's `src/`.
[ev: corpus B1231 §1231.4]
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/buildingComplexes.txt:105-113`: a frozen action needs "a
public implementation method, which is named do CapitalizedName" with the same return type and parameter list as the
invocation method (`lint-action-handler`). Not documented by Tridium: the load error texts and the `doX()` before
`doX(Context)` order; the `@NiagaraAction` section (`slot-o-matic.txt:352-360`) names the annotation attributes only.

**The caller is `cx.getUser()` of the handler's Context, not the current thread.** Null-check it: a link, a timer or a
queued `ASYNC` action passes no Context (§ 2, § 3). A module can also cast `Thread.currentThread()` to
`com.tridium.util.ContextThread` and call `getContext()`; it compiles on every version (the 174-byte interface is in
`modules/baja.jar` of 4.13.2.18, 4.14.0.162 and 4.15.6.20, same hash). It gives a user only on a Fox thread: of the 26
files of the 4.14 decompiled tree that name it, one class implements it, `FoxServerThread extends Thread implements
ContextThread`, which returns the session Context (`com/tridium/fox/sys/BFoxServerConnection.java:168-176`). A servlet
(Jetty) thread, the engine thread and a link or timer call are not one, so there the module gets no user (a reviewed
production module logs "unknown"). `com.tridium` is also outside the Baja specification
(`niagara-help/devguide-clean/apiInfo.txt:54`); the course says to take the Context parameter "in case you need it for
permissions-checking" (`niagara-help/versions/4.15.6.20/course-text/2 Slots.txt:96-98`). `lint-private-api-import`
WARNs an import or a fully qualified use of `ContextThread` with its own row text, which points here.
`[ev: corpus B899 §899.4]` Source of the check: `~/niagara-research/docs/module-api-conformance-2026-11-30.md` §11e.

## 2 · Threading model — ordinary vs `ASYNC`

- An **ordinary** action runs **synchronously on the invoker's thread** (the servlet thread,
  the linking component's thread, the Workbench Fox thread).
- An **`ASYNC`** action is **queued for the single shared engine thread** and run there. The engine's own action
  queue, which the default `post()` feeds, coalesces by (component, action): the FIRST pending post wins and a later
  post of the same action, with another argument, is dropped. (A module's own `CoalesceQueue` of `Invocation`s keeps
  the LAST one instead: that is the other queue, spelled out below.) On the default `post()` the queued run has a
  NULL Context, so it has no user. Both facts are spelled out under "Which thread, exactly" below.
  `[ev: corpus B1316 §1316.1]` `[ev: code ActionQueue.java:28]` `[ev: code EngineManager.java:310]`

**Gotcha:** every timer callback and every `ASYNC` action in the VM shares that one engine
thread. Blocking inside an `ASYNC` action (HTTP call, disk I/O, `Thread.sleep`, a lock) stalls
**all** timers and other async actions station-wide. Do blocking work on a `BWorker`/off-engine
thread, never in an `ASYNC` handler (alarm-rt `escalateAlarms` declares flags 2068 and schedule-rt `cleanup` flags 16, both carrying `Flags.ASYNC` = 16). [ev: devguide `execution.txt`; code alarm-rt BAlarmService escalateAlarms 2068; code schedule-rt BControlSchedule cleanup]

**Short, bounded work is fine as a plain `ASYNC` action:** it moves the work off the caller's Fox thread onto the
engine thread, nothing more. The course's Lab 9 `BEngineThreadExecutor` sleeps 10 s in an `ASYNC` `execute`:
Workbench stays responsive while the engine thread freezes ("in extreme scenarios … an engine watchdog timeout"),
and the certification exam accepted an `ASYNC` `export` action that writes one history CSV. Keep a plain `ASYNC`
handler for short, bounded work; for long or unbounded work override `post()` (below).
`toolbelt/lint-async-blocking.sh` (G28) flags an `ASYNC` handler that blocks; it stays WARN-only and never becomes a
FAIL. `[ev: course Lab Instructions.txt:1644-1647,1711-1721]`
`toolbelt/lint-async-blocking.sh` also WARNs the same blocking calls in `changed()`, `started()`, `stopped()`,
`atSteadyState()`, `onExecute()` and the `do<Name>` of an action a `Clock.schedule*` call names: they run on the thread
that set the slot, the engine thread or a driver thread, and the row names the callback; a lambda or an anonymous class
in the callback (the hand-off to a worker) and a `post()` override that queues an `Invocation` are not judged. A
private method of the class that the handler or callback calls is read too (one level), and `TimeUnit` sleeps and
`Future.get()` count as waits.
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/execution.txt:44,46` "all timer callbacks and async actions
in the VM share the same engine manager thread, so developers should be cautious not to consume this thread except for
short periods".
`[ev: issue #1205]` `[ev: corpus B1474 §1474.7 K2]` `[ev: corpus B1470 §1470.4]`
`[ev: retro n4-course-handson-services-history-threading Δ2]`

**Which thread, exactly** (baja and fox-rt 4.14.0.162 vineflower; 4.15 not verified) `[ev: retro n4-course-threading-jobs-doctrine Δ3]` `[ev: corpus B1238 §1238.3-§1238.5]`:
- A plain action invoked from Workbench runs inline on that session's ONE serial `Fox:Dispatcher:<hash>` thread
  (`fox/session/SessionDispatcher.java:16,46-66`; `ComponentSlotMap.invoke` calls the `do` method on the caller's
  thread, `:1315-1340`). A `do` method that blocks freezes every later request of that session; the client gives
  up after `Fox.requestTimeout` = 60 s (`fox/session/Fox.java:28`) while the station thread stays pinned.
- An `ASYNC` action's default `post()` enqueues on `Nre:Engine`, returns nothing and only logs an exception.
- **The two coalescing queues keep opposite winners**
  `[ev: retro devguide415-r2-runtime-contracts-formats Δ1]` `[ev: corpus B1316 §1316.1]`:
  the engine's `ActionQueue`, the one the default `post()` reaches, keeps the FIRST pending entry per (component,
  action) and drops a later post with another argument (`com/tridium/sys/engine/ActionQueue.java:26-28,80-88`:
  `enqueue` adds only when no equal entry is queued, and `equals` ignores the argument), so post a no-argument
  "recalculate" and read the current slots inside it; a `CoalesceQueue` of `Invocation`s, a queue the module builds
  and feeds from its own `post()`, keeps the LAST one: `Invocation.coalesce` returns the newcomer and `enqueue` stores
  it in the old entry, which keeps its place in line (`javax/baja/util/Invocation.java:49-50`,
  `javax/baja/util/CoalesceQueue.java:47-56`; the help source says "last Invocation wins"). The engine queue also
  drops a post of the action that is running right now, made from the engine thread (`EngineManager.java:293-299`).
  `[ev: code CoalesceQueue.java:47-56]` `[ev: code EngineManager.java:293-299]`
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/execution.txt:44-48`: the default engine combines
  pending calls into one execution per cycle. A subclass can override `post()` to schedule its own work.
  `toolbelt/lint-async-arg-queue.sh` WARNs an action declared through `@NiagaraAction` with `Flags.ASYNC` and a
  `parameterType` in a class with no `post(Action, ...)` override: three calls with 21, 22 and 23 before the next engine
  pass run once, with 21, and a failure is only logged. The lint skips overrides; it cannot infer their queue policy.
  Not documented by Tridium: the first-wins rule is read from the code, not stated in the help. `[ev: issue #1251]`
  `[ev: code ActionQueue.java:26-43,76-87; ComponentSlotMap.java:1328-1335; EngineUtil.java:33-41]`
  `[ev: corpus B1238 §1238.4]` (`EngineManager` is byte-identical in 4.15.6.20, B1468 §1468.6; `ActionQueue` was not
  compared there.)
- **A queued ASYNC action runs with a null Context** (`EngineManager.java:306-310`: `doInvoke(…, entry.arg, null)`):
  never read `cx.getUser()` there; check permissions before posting (`types/security.md` § 2.4).
  `toolbelt/lint-ord-target-context.sh` WARNs a `cx.getUser()` read in such a handler, in a class whose `post()` does not
  queue the Context. `[ev: issue #1561]`
- **An `ASYNC` action on the default `post()` is not audited, even for a logged-in user.** The queued run has a null
  Context, and the framework writes the `Invoked` record only when the Context has a user
  (`com/tridium/sys/engine/EngineUtil.java:33-35`); a `post()` override that queues
  `new Invocation(this, action, arg, cx)` keeps the Context (`Invocation.run()` invokes with the Context it was
  built with, `javax/baja/util/Invocation.java:24-26`), so that run is permission-checked and audited. A command that
  must be traceable is synchronous, keeps the Context in `post()`, or its handler writes its own record.
  `toolbelt/lint-async-audit.sh` WARNs a visible (not `HIDDEN`) `ASYNC` action in a class with no such `post()`
  override. `[ev: issue #1208]` `[ev: corpus B1471 §1471.3.4]` `[ev: corpus B1477 §1477.2]`
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/security/security.txt:159,215`: the permission check and
  the audit record both need a non-null Context with a user. Not documented by Tridium (`lint-async-audit`): that an
  `ASYNC` action runs through `post()` without one.
- **The sanctioned offload** for slow work is an `ASYNC` action whose `post()` override hands
  `new Invocation(this, action, arg, cx)` to the module's own executor or worker, which calls `invoke()` on it.
  **Never run a handler through `this::doX`, `new Thread(() -> doX(…))` or a pool task that calls `doX`:** that skips
  the invoke path (permission check on the Context's user, slot knobs, action event) `[INFER]`, and the handler then
  runs on a JDK thread the engine does not know. `toolbelt/lint-action-handler.sh` WARNs `this::doX` and
  `new Thread(() -> doX(` of a declared action (course F3). [CERT] `com/tridium/sys/schema/ComponentSlotMap.java:
  1315-1360` (`invoke` runs the check, then the handler, then `knobs.propagate`)
  Worked fixture: `BPanOffload.java` in fixtures/MinimalPan (`scaffold-module.sh --with-offload` emits it).
- **A full or shut-down bounded executor** rejects work (`RejectedExecutionException` under the JDK default policy):
  catch it in `post()` and report it (fault the status and log), or fall back with
  `return super.post(action, arg, cx);`, which queues it on the engine's action queue. [CERT]
  `javax/baja/sys/BComponent.java:590-593` (vineflower baja 4.14.0.162; :1259-1262 in 4.15.6.20). Never call `invoke()`
  from `post()`: that
  runs the slow work on the caller's thread. Never let the exception escape.

## 3 · Action flags

The flags that matter on an action. Every slot flag and its letter: `types/logic.md` § Slots — flags.

| Flag | Hex | Effect |
|---|---|---|
| `HIDDEN` | 0x04 | not shown in the Workbench Actions menu; not exported as an oBIX `<op>` |
| `ASYNC` | 0x10 | queue (first post wins) + run on the shared engine thread; null Context on the default `post()` (see §2) |
| `OPERATOR` | 0x100 | invocable with operator-level permission (else admin-invoke is required) |
| `CONFIRM_REQUIRED` | 0x80 | Workbench shows a confirmation dialog before invoking |
| `NO_AUDIT` | 0x800 | no `Invoked` audit record for a caller with a user; a timer, link or queued call has none anyway (§ 3) |

**`CONFIRM_REQUIRED`** is the right guard for destructive / irreversible actions — a
`faultReset`, `resetStatistics`, `clearLastTimestamp`, `changeDeviceUuid`. Zero-cost safety
against a fat-finger invoke. [ev: code `Flags.java` CONFIRM_REQUIRED=0x80; code driver-rt javax/baja/driver/util/BPollScheduler.java:136 resetStatistics; code bacnet-rt javax/baja/bacnet/export/BLocalBacnetDevice.java:609 changeDeviceUuid]

**Rule — a destructive action declares `flags = Flags.CONFIRM_REQUIRED`.** An action is destructive when a whole
word of its `name`, split at its capitals, is `reset`, `clear`, `delete`, `remove`, `purge`, `wipe`, `factory`,
`restart`, `reboot` or `overwrite` (`faultReset` and `resetCounter` match; `presetValues` and `cleared` do not).

- **Where the list comes from:** the verbs of the kit's own examples above (`faultReset`, `resetStatistics`,
  `clearLastTimestamp`; `clearHistory` and a device wipe in `types/security.md` § 2.2) and the destructive verbs of
  the same kind. Tridium declares it the same way: `clearLastTimestamp` is `HIDDEN | CONFIRM_REQUIRED`
  (rdb-rt `BRdbmsHistoryDeviceExt.java:107-110`). The check reads the name only, so it is narrow on purpose: it cannot
  see `changeDeviceUuid` or `migrateToOptimizedTableIndexes` (Tridium flags the latter,
  `BRdbmsHistoryDeviceExt.java:120-124`); declare the flag on such an action yourself when it destroys data.
- **Combine with `|`:** `flags = Flags.OPERATOR | Flags.CONFIRM_REQUIRED` when operators may run it. Leave
  `OPERATOR` off unless an operator really must be able to do it (`types/security.md` § 2.2: destructive means admin).
- **Not documented by Tridium:** no developer-guide page says a destructive action needs `CONFIRM_REQUIRED`; the name
  convention and the gate are a local rule.
- **The gate:** `toolbelt/lint-confirm-required.sh <src-root>` FAILs a `@NiagaraAction` whose name matches and whose
  `flags` lack `CONFIRM_REQUIRED`. A waiver is `// lint-confirm-required: waived <reason>` on the line of the
  `@NiagaraAction` or on a `//` comment line directly above it; the reason is mandatory, and a bare marker FAILs on
  any `@NiagaraAction`, destructive or not. A `name` that is not one string literal (a constant, a concatenation)
  is not judged and gets a `WARN` row (`name not a literal: not judged`; exit 1 under `--strict`), never waived.
- **Run it by hand**, on a module's `src/` when you add or rename an action: `report-module` does not run it. It judges
  the name only, so it also FAILs correct code such as a dialog's button handler (`removePressed`, `removeRow`) or a
  protocol action no operator invokes (`removeCovSubscription`); read each row before adding the flag. [ev: issue #1801]
- **The flag is a prompt in the client, not authorization.** Workbench's invoke command asks
  (`InvokeActionCommand.java:42-51`) and so does the bajaux `invokeAction` (`feDialogs.js:111-123,801`); the
  extracted corpus holds no check of the flag on the station side, so a link, a program, `invoke()` from code, a
  servlet or an RPC handler gets no prompt `[INFER]`. Who may run the action is decided by the permission rules:
  pair every flagged action with `types/security.md` § 2.2 (tier), § 2.2a (the flag is a UI hint) and § 2.4 (check
  permission before `post()`). It is not a credential step-up either (`types/dashboard.md:338`).
  [ev: code baja javax/baja/sys/Flags.java:190,445]
  [ev: code bajaui-wb javax/baja/ui/commands/InvokeActionCommand.java:42-51]
  [ev: code webEditors-ux rc/fe/feDialogs.js:111-123,801]
  [ev: devguide `slot-o-matic.txt`] [ev: code docSource BRdbmsHistoryDeviceExt.java:107-110,120-124]

**An operator action that leaves an audit record** has `OPERATOR`, no `HIDDEN`, no `ASYNC` and no `NO_AUDIT`, and its
handler passes the Context on:

```java
@NiagaraType
@NiagaraProperty(name = "limit", type = "double", defaultValue = "0.0", flags = Flags.OPERATOR)
@NiagaraAction(name = "applyLimit", parameterType = "BDouble", defaultValue = "BDouble.DEFAULT", flags = Flags.OPERATOR)
public class BLimit extends BComponent
{
  public void doApplyLimit(BDouble value, Context cx) { set("limit", value, cx); }   // cx: the operator, for the audit
}
```

`[ev: issue #1773]`

**`NO_AUDIT` removes the audit record of a caller that has a user; nothing else.** The `Invoked` record is written
only when the invoke carries a user and the action has no `NO_AUDIT` flag
(`com/tridium/sys/schema/ComponentSlotMap.java:1365-1367`, 4.14.0.162). The devguide says the same: "Component
modifications are only audited when the modification method is passed a non-null Context with a non-null BUser"
(`niagara-help/devguide-clean/security/security.txt:215`). So:

1. **A timer, a link and the default async queue invoke with no user, so they never write a record, with or without
   the flag.** A timer ticket calls `EngineUtil.invoke(component, action, arg, null)`
   (`com/tridium/sys/engine/NClockTicket.java:98`); a link calls `getTargetComponent().invoke(targetAction, arg)`
   (`javax/baja/sys/BLink.java:709,772,804`), which passes a null Context
   (`javax/baja/sys/BComponent.java:585-587`); the default `post()` of an `ASYNC` action drops the Context
   (`BComponent.java:590-593`, 4.15.6.20 :1259-1262, `com/tridium/sys/engine/EngineManager.java:310`). Observed live (a
   lab station,
   4.14.0.162, 2026-11-30): an override that ended by its timer left no audit record. A per-minute callback therefore
   cannot flood the audit trail. The same call sequence is in 4.15.6.20 (by bytecode).
   `[ev: corpus B1477 §1477.3]` `[ev: corpus B1477 §1477.8]`
2. **`NO_AUDIT` matters only when a caller with a user Context can reach the action;** it then removes that caller's
   record. That is the reason to put it on a hidden internal callback that a person's call could still reach
   (`[INFER]`: it is what Tridium's own flags are for), not to "keep the trail clean" of timer ticks.
   `[ev: corpus B1477 §1477.6]`
3. **On an action a person operates, the flag removes that person's record: do not set it there.**
   `toolbelt/lint-no-audit-visible.sh` FAILs `Flags.NO_AUDIT` on an action without `Flags.HIDDEN` and on a
   property that carries it without `Flags.READONLY` (a user's write to a property is audited the same way; the
   station writes a readonly one itself); a
   `// lint-no-audit-visible: waived <reason>` comment on the slot's line or the comment line above turns the row into
   a WARN that prints the reason. Only the named flag is read, not a numeric flags value. `[ev: issue #1208]`
   `[ev: corpus B1471 §1471.3.4]`
   [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/security/security.txt:201-215`: every action invocation
   and property change is audited when the call carries a user Context; `NO_AUDIT` removes that record
   (`lint-no-audit-visible`). Not documented by Tridium: the flag's name and effect (`Flags.java`, above).

Tridium's own code consistently sets `HIDDEN|NO_AUDIT|ASYNC` on internal callbacks (escalateAlarms, expire,
retrieveResults). [ev: code `Flags.java` NO_AUDIT=0x800]

Timer-callback actions are conventionally `HIDDEN|ASYNC` (+ `NO_AUDIT`). [ev: code alarm-rt `BAlarmService.java:168` escalateAlarms = `newAction(2068)` = HIDDEN|ASYNC|NO_AUDIT]

## 4 · Typed arguments and return values

Declare a parameter and/or return type on the annotation:

```java-pseudo
@NiagaraAction(
    name = "ackAlarm",
    parameterType = "BAlarmRecord",
    defaultValue = "new BAlarmRecord()",   // REQUIRED whenever parameterType is set
    returnType = "BBoolean")
public BBoolean ackAlarm(BAlarmRecord r) { return (BBoolean) invoke(ackAlarm, r, null); }
public BBoolean doAckAlarm(BAlarmRecord r) {
    // If you clamp, round or default r here, report the APPLIED value (a status slot or your own audit record):
    // the station's Invoked record holds r as the caller sent it.
    ...
}
```

- `parameterType` / `returnType` are ORD type spec strings (`"baja:RelTime"`, `"BAlarmRecord"`).
- **`defaultValue` is mandatory when `parameterType` is present** — omit it and slot-o-matic
  errors at build. A `BStruct` parameter renders in Workbench as a multi-field argument dialog [INFER].
[ev: devguide `slot-o-matic.txt`; code alarm-rt BArchiveAlarmProvider ackAlarm BAlarmRecord BBoolean]

**The `Invoked` record holds the argument as sent, not as applied.** Its value is the text of the argument the caller
sent, `arg.toString(cx)` [CERT] (`V=organized/baja/baja/vineflower`:
`V/com/tridium/sys/schema/ComponentSlotMap.java:1366`,
`V/com/tridium/sys/schema/ComplexSlotMap.java:1719-1731`), so an action that clamps, rounds or defaults its argument
is recorded with the value before the change. Live case (a lab station, 4.14.0.162, 2026-11-30) `[CERT-live]`: an
override invoked with duration 0 was recorded as `permanent`, because the argument prints that for a zero duration,
and the station ended it after 60 s, because the handler replaces a zero or too long duration with the maximum
afterwards [CERT] (`C=organized/docSource/docSource-doc/extracted/control-rt/javax/baja/control`:
`C/util/BOverride.java:131-136`, `C/WritableSupport.java:223-233`). An action that rewrites its argument therefore
reports the applied value itself, in its own audit record (`types/logic.md`, the audit recipe) or in a read-only
status slot, or gives the argument type a `toString(Context)` that cannot mislead. `[ev: corpus B1477 §1477.2]`
`[ev: corpus B1477 §1477.6]` No lint checks this yet; a lint that finds clamped arguments is not built.

## 5 · Actions vs `@NiagaraTopic`

An **action** is behavior invoked by a command or a link. A **topic** is an *event source*:
no storage, no behavior — it is the SOURCE side of a trigger link, fired in code with
`fire(topic, event, cx)`.

```java-pseudo
@NiagaraTopic(name = "defrostStarted", eventType = "BStatusBoolean", flags = Flags.SUMMARY)
public Topic defrostStarted() { return defrostStarted; }
// in your logic:
fire(defrostStarted, evt, null);   // cx = null is the normal case for autonomous events
```

Choose a **topic** when many listeners should react to one event (let links drive their target
actions); choose an **action** when a caller issues a direct command. A control component that
wants downstream reaction to "defrost started" should fire a topic, not expose an action callers
must know to invoke. [ev: devguide `execution.txt`; corpus B538; code report-rt BReportSource newTopic()/fireOut()]

## 5a · Property, action or topic — choose by meaning

Setting a slot and invoking an action are two contracts, and the component model keeps them apart: a property is a
storage location, an action is behavior invoked by a command or an event, a topic is the source of an event
[CERT-doc] `niagara-help/devguide-clean/componentModel.txt:14,16,18`. Pick by what the thing means, not by what is quicker
to draw in the wire sheet:

- a **property** for what the station must remember or show (a setpoint, a mode), with `OPERATOR` and facets;
- an **action** for a command (reset, start, acknowledge), with `CONFIRM_REQUIRED` where it applies (§ 3);
- a **topic** for "it happened", fired with `fire(topic, event, cx)` (§ 5).

| Wrong choice | What it costs |
|---|---|
| A command sent as a property | Lost when the value is already there: a set of a value equal to the stored one returns before the permission check, `changed()`, link propagation and the audit row (`ComplexSlotMap.java:637`). It is saved in the bog and audited as "Changed" with the old and the new value (`:814`). |
| A state sent as an action | Nothing for a graphic, a link or a restart to read. Any number of links may invoke it (the one-link-per-slot check covers property targets only). It is audited as "Invoked" with its argument (`ComponentSlotMap.java:1366`). |
| A boolean "command" property that code sets back to false | Two writes, two change events and two audit rows; it can be saved, or linked, as true. |

`toolbelt/lint-setter-action.sh <src-root>` WARNs both patterns (advisory, `--strict` makes it exit 1): a visible action
named `set` plus an upper-case letter (`setThreshold`) whose handler is one slot assignment, and, in
`changed(Property p, ...)`, a branch for `p == X` that sets `X` back to false. `// setter-action-ok: <reason>` on the line
above the handler, or the call, waives a row. `[ev: issue #1267]` `[ev: corpus B1477 §1477.2]`
`[ev: code ComplexSlotMap.java:637]` `[ev: code ComponentSlotMap.java:1366]`
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/security/security.txt:201-215`: "Action invoked" and
"Property changed" are each audited (the two rows of the table, `lint-setter-action`).

## 6 · Serving an action over the wire — surfaces differ

The same logical "call a server method" maps to **different surfaces** with different RBAC and
consumers:

- **`@NiagaraAction`** → invoked over oBIX `<op>` POST, Fox, and the Workbench Actions menu;
  routed through `ObixUtils.serviceInvoke` → `BComponent.invoke`; admin-invoke by default
  unless `OPERATOR`.
- **`@NiagaraRpc`** → one method registry with two wires: `/rpc` (JSON POST, CSRF-gated, session auth) for a plain
  HTTP client, and BOX `sys/rpc` for `baja.rpc(ord, method, …)` from a bajaux view; no servlet subclass needed.
  `baja.rpc` goes over BOX, not `/rpc`: `types/data-access.md` § 8 holds the table, the Context each wire passes and
  the `transports` rule. [CERT] `com/tridium/box/BSysChannel.java:200-201` (4.14 vineflower)
  `toolbelt/lint-niagara-rpc.sh` FAILs a last parameter that is not `Context` (`no-context`) and WARNs when
  `transports` omits box while a JS in the root calls `baja.rpc(` (`no-box-transport`).
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/niagaraRpc.txt:6`: an RPC "can be invoked from FOX, BOX
  (and BajaScript) and through a Web Servlet" (the transports). Not documented by Tridium: the `unrestricted` and
  write-check rules (the page defers to the `NiagaraRpc` interface comments).

**Gotcha:** a custom `-ux` view that needs a server-side callable should use `@NiagaraRpc`
(the bajaux-native path: BOX session on `baja.rpc`, CSRF filter on `/rpc`), NOT `@NiagaraAction` (which is
oBIX/Fox-facing). Mixing them up yields either a missing CSRF gate or a non-discoverable action. See
`types/dashboard.md` for the serving-recipe decision table. [ev: corpus B507; B822]

---

**See also:** `types/logic.md` (slot flags, BStatus), `types/logic-authoring.md` (lifecycle,
BQL, ORD), `types/security.md` (per-action RBAC, audit), `types/dashboard.md` (@NiagaraRpc serving).
