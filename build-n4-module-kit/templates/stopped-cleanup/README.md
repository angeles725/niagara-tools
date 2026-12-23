# templates/stopped-cleanup

The order in which a component gives its resources back in `stopped()`: cancel the timers, shut the executors down
with a bounded wait, then unsubscribe, with every step run even if an earlier one threw. There is no
`scaffold-module.sh --type` for it: copy the files into a module made with `--type library`, as § Use says. This
README is not copied. The guide side is `types/logic-authoring.md` § Tear down in `stopped()`.

## What is in the module

| File | Role |
|---|---|
| `BModuleACleanup` | the adapter: a periodic tick, a named executor and a subscriber, released by `stopped()` in order |
| `model/StopSequence` | the ordered steps, one outcome each, a failed step does not stop the rest; no Baja import |
| `model/ShutdownWait` | `shutdown`, wait, `shutdownNow`, wait: at most twice the grace period you pass; no Baja import |
| `srcTest/.../model/StopSequenceTest`, `ShutdownWaitTest` | their pure JUnit tests (10 together) |
| `module-permissions.xml` | the `MANAGE_EXECUTION` request that lets `stopped()` shut the executor down |
| `module-include.xml`, `module.lexicon` | the type registration and its display name, to merge into the module's own |

## The order, and why

1. **Timers first.** The tick is what submits work to the executor. Cancel the source before the sink, so no task is
   queued behind a shutdown that has already begun. The stock service has the same order: its `serviceStopped` cancels
   the ticket and then stops the worker. `Ticket.cancel()` is safe after the ticket has expired.
   `[ev: code BWeatherService.java]` `[ev: code javax/baja/sys/Clock.java:274-280]`
2. **Executors second, with a bound.** `ShutdownWait.within(service, graceMillis)` is `shutdown()`, a wait, then
   `shutdownNow()` (an interrupt) and a second wait: at most `2 * graceMillis`. `ExecutorUtil.shutdown` does the same
   with 10 s twice, up to 20 s with `stopped()` held, and `stopped()` "should be kept short". A task that outlives the
   bound is reported in the log, not waited for. `[ev: code javax/baja/util/ExecutorUtil.java:43-67]`
   [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/execution.txt:24`
3. **Subscriptions last.** A task that is still draining reads the components the subscriber holds. A component stays
   subscribed while a `Subscriber` holds it, and a proxy point is refreshed while it is subscribed; unsubscribe
   before the last task is done and that task may read a value nobody refreshes. [CERT-doc]
   `niagara-help/versions/4.15.6.20/devguide-clean/remoteProgramming.txt:82-90`
   `[ev: code javax/baja/sys/Subscriber.java:402-405]`
4. **`super.stopped()` last**, after every step (`types/logic-authoring.md` § Tear down in `stopped()`).

What the engine has already done when `stopped()` runs: `isRunning()` is false, and the component's own `BLink`
children are deactivated, because `ComponentSlotMap.stop()` clears the running state and `EngineManager.stop`
deactivates the links before it calls `stopped()`. So no link feeds `stopped()` new work, and a link the module made
itself and holds in a field is the module's to release in step 3. `[ev: code ComponentSlotMap.java:1421-1431]`
`[ev: code EngineManager.java:115-123]`

**Where this differs from issue #1561.** The issue text lists "executors, then timers, then links". This template
puts the timer first, for the reason in step 1: the tick is a producer of work for the executor. It is the kit's
design reasoning, not a rule Tridium states; a station test that stops the component with a tick due and a task
running (§ Test it) is what would settle it. `[ev: issue #1561]`

**A failed step.** `StopSequence` catches an `Exception` from a step, records it, and runs the next one: a ticket
already gone must not leave an executor running and a subscriber registered. `stopped()` logs one line with every
step's outcome when any failed. An `InterruptedException` sets the thread's flag again. An `Error` is not caught.

## Add to an existing module

1. Copy `ModuleA-rt/src` and `srcTest` into your module's `<Module>-rt/`.
2. Rename in the paths, file names and text: `com.example` (`com/example`) to your package group, `ModuleA` to
   `<Module>`, and the lowercase `modulea` to `<Module>` in lower case.
3. Add the type inside `<types>` of `<Module>-rt/module-include.xml`:

   ```xml
   <type class="com.example.ModuleA.BModuleACleanup" name="ModuleACleanup"/>
   ```
4. Copy the key lines of `ModuleA-rt/module.lexicon` into yours (each key once).
5. Copy `module-permissions.xml`, or add its `<req-permission>` to yours (the plumbing row of the map lists the file).
6. No gradle change: it needs only `:baja`, which the module already has.
7. Add to the table of `MODULE-MAP.md` in the module root (renamed as in step 2). The rows name the tests the map requires,
   and every class under `model/` keeps its own `<Class>Test`:

   | Concern | Part | Files | Tests | Change here when |
   |---|---|---|---|---|
   | cleanup | rt | ModuleA-rt/src/com/example/ModuleA/BModuleACleanup.java; ModuleA-rt/src/com/example/ModuleA/model/StopSequence.java; ModuleA-rt/src/com/example/ModuleA/model/ShutdownWait.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/StopSequenceTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/model/ShutdownWaitTest.java | the teardown steps, their order or the grace period changes |
8. Run `toolbelt/run-pure-test.sh --all <root>/<Module>-rt` (0 failures), then `toolbelt/report-module.sh <root>` (0 FAIL).

## Use

1. Add the files (§ Add to an existing module); a new module starts from
   `scaffold-module.sh <Mod> <out> --vendor <v> --type library`.
2. Keep the three steps and the order; replace the tick's work (`slowWork`) and what is subscribed. Add a step by
   `.step("name", () -> ...)` in the place its dependencies say.
3. Run `:slotomatic` before `:jar`: the `tick` action is generated, so `stub-compile` lists this one file in its
   baseline (`cannot find symbol (variable tick)`).

`lint-timers.sh` passes `timer-ticket` (the cancel is reached from `stopped()`); `jdk-thread` FAILs only if the module
drops the `MANAGE_EXECUTION` request.

## Test it

`toolbelt/run-pure-test.sh --all templates/stopped-cleanup/ModuleA-rt` runs `StopSequenceTest` and `ShutdownWaitTest`.
The adapter needs a station: stop the component with a task that sleeps and expect `stopped()` to return within
`2 * GRACE_MILLIS` with no thread named `ModuleA-cleanup` left; restart it and check the spy page for one
subscriber, not two.
