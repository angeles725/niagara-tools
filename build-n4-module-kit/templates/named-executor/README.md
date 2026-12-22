# templates/named-executor

A component that runs blocking items on a named, bounded executor: it is created in `started()` and shut down in
`stopped()`. There is no `scaffold-module.sh --type` for it: copy the files into a module made with `--type library`,
as § Use says. This README is not copied. The guide side is `types/logic.md` § Named executors. For a stream of items
with counters and a station-visible queue, `templates/background-worker` is the fuller shape; this one is the lighter
choice when the work is a few JDK calls and the component needs no queue slots.

## What is in the module

| File | Role |
|---|---|
| `BModuleAExporter` | the adapter: builds the executor in `started()`, `submit(Runnable)`, shuts down in `stopped()` |
| `model/BoundedExecutor` | the one-thread, bounded-queue executor, with a name from the factory it is given; no Baja import |
| `srcTest/.../model/BoundedExecutorTest` | its pure JUnit test: the bound, one task at a time, the name, the idle thread, bad input |
| `module-permissions.xml` | the `MANAGE_EXECUTION` request that lets `stopped()` shut the executor down |
| `module-include.xml`, `module.lexicon` | the type registration and its display name, to merge into the module's own |

## The Niagara calls, and what each one does

All three are in `javax.baja.util`, read from the 4.15.6.20 source:

- `ConcurrencyUtil.defaultThreadFactory(prefix)` is the JDK default factory with `prefix-` put in front of each
  thread's name, so a thread dump says whose thread it is. `[ev: code javax/baja/util/ConcurrencyUtil.java:28-47]`
- `ExecutorUtil.newSingleThreadBackgroundExecutor(name, keepAlive, unit)` is a `ThreadPoolExecutor` of 0 core and 1
  maximum threads over **an unbounded `LinkedBlockingQueue`**: the thread exits after `keepAlive` idle and the next
  task starts another. Its thread's name comes from `com.tridium.nre.util.NamedThreadFactory`, whose source is not in
  this kit's trees, so the name format is not stated here. `[ev: code javax/baja/util/ExecutorUtil.java:89-100]`
- `ExecutorUtil.newSingleThreadBackgroundScheduledExecutor(name, keepAlive, unit)` is the scheduled form, and the
  four-argument form adds `isDaemon` (since 4.13). Use it only when the periodic work blocks; a short timed callback is
  `Clock.schedule`. `[ev: code javax/baja/util/ExecutorUtil.java:122-165]`
- `ExecutorUtil.shutdown(service)` is `shutdown()`, a wait of up to 10 s, `shutdownNow()` and a second wait of up to
  10 s: **up to 20 s inside `stopped()`**, a callback the devguide says "should be kept short". Its tasks must end when
  interrupted. `templates/stopped-cleanup` has the same three steps with the wait as a parameter.
  `[ev: code javax/baja/util/ExecutorUtil.java:43-67]`
  [CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/execution.txt:24`

**Why the template builds its own executor.** The queue of the `ExecutorUtil` single-thread executor has no bound, so a
producer that outruns a blocked task grows the heap until it is full (the same failure as `new Queue()`,
`types/logic-authoring.md` § Provider-in-service pattern). `BoundedExecutor` is the same shape with an
`ArrayBlockingQueue` and the `AbortPolicy`: a task that does not fit is refused with `RejectedExecutionException`, the
caller is never blocked, and `BModuleAExporter.submit` counts the refusal. Use the `ExecutorUtil` call itself when the
producer is bounded by construction (one operator action at a time). `[ev: issue #1559]` `[ev: corpus B667 §667.2]`

## The lifecycle

1. `started()` calls `super.started()`, then builds the executor. Only allocation happens; no thread starts until
   the first task.
2. `submit` refuses when the component is not running or the executor is gone, and when the queue is full.
3. `stopped()` clears the field first, so a `submit` during the wait is refused, then shuts the executor down, then
   calls `super.stopped()` last.
4. `shutdown()` and `shutdownNow()` need `RuntimePermission "modifyThread"`, which the `MANAGE_EXECUTION` group
   grants: without the request the denial is only logged at stop and the thread outlives the component
   (`types/logic.md` § Off-engine work).

`toolbelt/lint-unbounded-thread.sh --strict` and `lint-unbounded-queue.sh --strict` are clean on this source;
`lint-timers.sh` `jdk-thread` FAILs only if the module drops the `MANAGE_EXECUTION` request.

## Add to an existing module

1. Copy `ModuleA-rt/src` and `srcTest` into your module's `<Module>-rt/`.
2. Rename in the paths, file names and text: `com.example` (`com/example`) to your package group, `ModuleA` to
   `<Module>`, and the lowercase `modulea` to `<Module>` in lower case.
3. Add the type inside `<types>` of `<Module>-rt/module-include.xml`:

   ```xml
   <type class="com.example.ModuleA.BModuleAExporter" name="ModuleAExporter"/>
   ```
4. Copy the key lines of `ModuleA-rt/module.lexicon` into yours (each key once).
5. Copy `module-permissions.xml`, or add its `<req-permission>` to yours (the plumbing row of the map lists the file).
6. No gradle change: it needs only `:baja`, which the module already has.
7. Add to the table of `MODULE-MAP.md` in the module root (renamed as in step 2). The rows name the tests the map requires,
   and every class under `model/` keeps its own `<Class>Test`:

   | Concern | Part | Files | Tests | Change here when |
   |---|---|---|---|---|
   | executor | rt | ModuleA-rt/src/com/example/ModuleA/BModuleAExporter.java; ModuleA-rt/src/com/example/ModuleA/model/BoundedExecutor.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/BoundedExecutorTest.java | the executor, its capacity or what it runs changes |
8. Run `toolbelt/run-pure-test.sh --all <root>/<Module>-rt` (0 failures), then `toolbelt/report-module.sh <root>` (0 FAIL).

## Use

1. Add the files (§ Add to an existing module); a new module starts from
   `scaffold-module.sh <Mod> <out> --vendor <v> --type library`.
2. Put the module's blocking work in the `Runnable` a caller passes to `submit`. Write results back with
   `set(slot, value, cx)` and the Context of the caller; end the task when its thread is interrupted.
3. Run `:slotomatic` before `:jar`.

## Test it

`toolbelt/run-pure-test.sh --all templates/named-executor/ModuleA-rt` runs `BoundedExecutorTest` (5 tests). The adapter
needs a station: submit `CAPACITY + 2` blocking tasks and expect one refusal; stop the component with a task running and
read the station log for a denied `modifyThread` (the request is missing) or a clean stop.
