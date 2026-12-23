# Type: background worker — slow or blocking work off the engine thread, behind a bounded queue

A component that must call a device, a web service or a database does not do it in `started()`, `changed()`, a link
callback or a timer callback: those run on the station's shared engine thread, and a blocked engine thread stalls
every timer and every async action in the station. This card says where such work goes, and the scaffold gives the
shape that is safe to copy: a `BWorker` over a bounded queue.

Scaffold: `scaffold-module.sh <Mod> <out> --vendor <v> --type background-worker` emits a worker component, its
bounded queue (Baja-free, with a JUnit test) and a strict module map; `--with-doc` adds a help part. Build and
deploy as a component module (`ng-deploy.sh --mode C`, a station restart).

Sources: devguide `execution.txt`; the `baja` decompile of `BWorker`, `BThreadPoolWorker`, `Worker`,
`ThreadPoolWorker`, `Queue`, `CoalesceQueue` and `Invocation` (`organized/baja/baja/vineflower/javax/baja/util/`,
under niagara-research); `types/logic.md` § Off-engine blocking I/O and `types/logic-authoring.md` § Background jobs
for the parts of this card that were already there. `[ev: issue #1549]`

## 1 · A worker, a job or a timer

Pick by what the work is, not by what is nearest to hand.

| The work is | Use | Why |
|---|---|---|
| A short callback at a time: a timeout, a retry tick, a periodic read of a slot, a few microseconds of code | `Clock.schedule` / `schedulePeriodically` | The callback is an action slot run on the shared engine thread, so it must stay short. The component must be mounted and running to create the timer. |
| One long run somebody starts and watches: an export, an import, a discovery; it has progress and a cancel | A `BJob` (`BSimpleJob`) submitted to the JobService | The job bar shows progress and cancel; one submit is one run on its own thread. `types/logic-authoring.md` § Background jobs. |
| A stream of small blocking items that arrive as the station runs: a device write per command, an HTTP call per event, a database row per sample | A `BWorker` over a bounded queue (this card) | One long-lived named thread, items in order, a bound on what waits, counters you can read. |
| The same action fired many times in a burst, where only the latest request matters | An ASYNC action (the engine manager coalesces it), or a worker over a `CoalesceQueue` | The engine manager runs an async action once per cycle however often it was invoked; a `CoalesceQueue` does the same for your own thread. |

What the documentation says, so the rule is not only this card's: `started()` and `stopped()` "should be kept short;
any lengthy tasks should be spawned off on another thread"; timers are created with `Clock.schedule()` and
`schedulePeriodically()` and their callbacks are action slots; "all timer callbacks and async actions in the VM share
the same engine manager thread, so developers should be cautious not to consume this thread except for short
periods"; and for an async action a subclass may override `post()` to schedule with its own queues and threads, using
`Invocation`, `Queue`, `CoalesceQueue`, `Worker`, `ThreadPoolWorker`, `BWorker` and `BThreadPoolWorker`.
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/execution.txt:24,36,46,48-62`
`[ev: corpus B1304 §1304.3]` `[ev: corpus B1419 §1419.3]`

A job that submits one item at a time is the wrong tool for a stream: every submit mounts a job component under the
JobService, and the sweep that removes finished jobs runs only when another job is submitted
(`types/logic-authoring.md` § Job results). A worker has no per-item component.

A single `Worker` thread is the default and the simplest to reason about: items run one at a time, in order. Reach for
`BThreadPoolWorker` only when the items are independent and thread-safe (§ 4).

## 2 · Bounded: why `new Thread(` and the Executors factories are flagged

An unbounded queue is a memory leak that waits for the first slow device. `javax.baja.util.Queue`'s no-argument
constructor sets a maximum size of `Integer.MAX_VALUE`; `new Queue(capacity)` is the bound, and `enqueue` throws
`QueueFullException` at it. `CoalesceQueue` is the same, with a hash table sized from the bound. A worker thread that
blocks for a minute behind a producer that submits ten items a second holds six hundred items; the same worker
behind a producer that submits a thousand a second holds sixty thousand, and nothing says so until the heap is full.
`[ev: code javax/baja/util/Queue.java:9-15,93-98]` `[ev: code javax/baja/util/CoalesceQueue.java:9-17]`

`toolbelt/lint-unbounded-thread.sh <src-root>` WARNs the three ways a module starts work with no bound on it, in main
sources (`srcTest/` is not read): `new Thread(`, `Executors.newCachedThreadPool()` (a thread for every task that
finds none idle, no upper limit) and `Executors.newFixedThreadPool()` / `newSingleThreadExecutor()` (a
`LinkedBlockingQueue` with no capacity). The `new Thread(` inside a `ThreadFactory.newThread(Runnable)` is no row:
that is how a bounded `ThreadPoolExecutor` names its threads. A bounded executor is clean:

```java-pseudo
new ThreadPoolExecutor(1, 1, 0L, TimeUnit.MILLISECONDS, new ArrayBlockingQueue<>(64), namedFactory,
  new ThreadPoolExecutor.AbortPolicy());
```

A named dedicated thread or an executor is production-grade when it is the only one, bounded and stopped
(`types/logic.md` § Off-engine work), so the rule is a WARN, never a verdict. When the thread really is fixed (one
boot thread started once and joined in `stopped()`), say why on the line above and the row is gone:
`// unbounded-thread-ok: <reason>`. A marker with no reason does not waive, and neither does one further up.
Limits: one file, no data flow; a thread started through a helper or a static import is not read.
`lint-unbounded-queue` is the sibling rule for a `new Queue()` or `new CoalesceQueue()` with no size behind a worker.
`[ev: issue #1549]` `[ev: corpus B667 §667.2]`
[CERT-doc] `niagara-help/versions/4.15.6.20/devguide-clean/execution.txt:46-62`: the framework's own utilities for
queues and threads are the ones listed there; a raw `Thread` or `Executors` call is not among them. Not documented by
Tridium (`lint-unbounded-thread`): the size limit itself, which is the kit's rule.

**What a full queue does is a decision, and the template makes it:** the item is refused, the producer is never
blocked (the producer is often the engine thread), and a `dropped` counter says it happened. The other honest answers
are to coalesce (a `CoalesceQueue`: a newer item is merged into an equal queued one by `ICoalesceable.coalesce`, so
the queue never holds two of them) or to drop the oldest. Never block the producer on a full queue, and never
answer with a larger bound until a number says the bound was the problem.

## 3 · The template

`--type background-worker` starts from the library fixture and lays `templates/background-worker/` over its `-rt`
part, the way `--type service` does. Under `<out>/<Module>/<Module>/`:

| File | What it is |
|---|---|
| `<Module>-rt/src/.../B<Module>Worker.java` | The Baja adapter: a `BWorker` with slots `capacity`, `queued`, `dropped`, `processed`, `lastResult` and the ASYNC action `submit`. |
| `<Module>-rt/src/.../model/BoundedWorkQueue.java` | The queue: bounded, thread-safe, counts what it refuses. No Baja import. |
| `<Module>-rt/srcTest/test/.../model/BoundedWorkQueueTest.java` | Its pure JUnit test: the bound, the drop count, close, the waits. |
| `<Module>-rt/module-permissions.xml` | The `MANAGE_EXECUTION` request that lets `stopped()` interrupt the thread. |
| `<Module>/MODULE-MAP.md` | A strict map: the worker with its queue and the queue's test, and the plumbing. |

How it fits together, in the order things happen:

1. **`started()`** builds the queue (`capacity` slots, at least 1) and `new Worker(todo)` over it, then calls
   `super.started()`. The order matters: `BWorker.started()` calls `startWorker()`, which calls
   `getWorker().start(name)`. `getWorker()` returns null before that, and `BWorker.spy` copes with null.
   `Worker.start` makes a daemon thread named by `getWorkerThreadName()`, the component's path by default.
   `isSteadyStateWorker()` returning true starts the thread at steady state instead, so it does not run during
   station load.
   `[ev: code javax/baja/util/BWorker.java:20-58]` `[ev: code javax/baja/util/Worker.java:45-59]`
2. **`submit`** is an ASYNC action. A caller (a link, an operator, other code) invokes it on its own thread; the
   framework calls `post(action, arg, cx)`, which the worker overrides to `offer(new Invocation(this, action, arg, cx))`
   and return null. `BWorker` has no `post` or `postAsync` of its own (`types/logic.md` § Off-engine blocking I/O); this
   `post` is `BComponent.post`, whose default sends the action to the engine manager and drops the Context.
   `[ev: code BComponent.java:590-593]` (4.14; :1259-1262 in 4.15.6.20)
3. **The work item is the `Invocation`.** It holds the component, the action, the argument and the **Context** of the
   caller. The worker thread runs it, `Invocation.run()` calls `doInvoke`, and the do-method is entered with that
   Context: `doSubmit(BString payload, Context cx)`. A do-method that takes a parameter and a Context is a normal action
   shape (`BLoggingService.doReloadSettings(BNameMap, Context)`). Pass `cx` to every write on another component and to
   every invoke so each has a user and an audit record (the worker's own read-only status slot is written without it: the
   submitter may hold no write permission on that slot `[ev: code BUser.java:902-911]`), and the user's
   permission check on the action still ran. An item that throws is logged by
   `EngineUtil.doInvoke`; a bare `Runnable` that throws is only `printStackTrace`d by `Worker`, so catch and log inside
   it. `[ev: code javax/baja/util/Invocation.java:15-26]` `[ev: code javax/baja/util/Worker.java:117-135]`
   `[ev: code EngineUtil.java:33-41]` `[ev: code BLoggingService.java:122]`
4. **The counters.** `queued` is the depth now, `dropped` the items refused (queue full, queue closed) or discarded at
   stop, `processed` the items finished. They are `TRANSIENT | READONLY` slots, written on every hand-off and every
   completion from whichever thread that is, with the read and the writes under one private lock so the last writer
   holds the newest numbers. A link on `queued` or `dropped` sees that rate. The queue's own numbers are the
   truth; the slots are a view.
5. **`stopped()`** is the clean stop. It calls `super.stopped()` first, which is `stopWorker()`: `Worker.stop()` clears
   `isAlive` and interrupts the thread, which wakes it out of its wait. Then it closes the queue: later offers are
   refused, and what was still queued is discarded and added to `dropped`, with one log line, instead of staying in the
   heap. `Thread.interrupt()` needs `RuntimePermission "modifyThread"`, which the `MANAGE_EXECUTION` group grants:
   without the request in `module-permissions.xml` the denial is only logged at stop and the thread outlives the
   component (`types/logic.md` § Off-engine work).

**What to change.** Put the module's blocking work in `doSubmit` (it is the one place that runs on the worker thread),
keep each item short enough that a stop interrupts it, and return on an `InterruptedException`. Rename the action and
its payload type to what the module hands over; keep the `post` guard (`isRunning()` and a queue that exists) and the
`dropped` log (the first drop, then every hundredth, so a stuck device cannot flood the log).

**Test it.** The queue is pure: `toolbelt/run-pure-test.sh <Module>-rt <pkg>.model.BoundedWorkQueueTest`. The adapter
needs a station: drive `submit` from a station test (`types/moduleTest.md`) and read `processed`, `dropped` and
`lastResult`; with the worker blocked, submit `capacity + 1` items and expect `dropped` to be 1.

## 4 · `BThreadPoolWorker`, and the limits of both

`BThreadPoolWorker` is a `BWorker` with a `maxThreads` property (default 4, minimum 1); its `getWorker()` must be a
`ThreadPoolWorker`, because `updateMaxThreads()` casts it. The `Worker` thread still takes each item from the queue,
and hands it to an idle pool thread, starting one up to `maxThreads`; when all are busy it holds that one item and
retries every 250 ms, so the queue stays the one bound for the whole pool (plus the item in hand). A pool thread idle
for 10 s expires (`niagara.threadPoolWorker.idleExpiration`). To move the template to a pool: extend
`BThreadPoolWorker`, build `new ThreadPoolWorker(todo)`, and make `doSubmit` safe to run on several threads at once:
items finish in no fixed order, and a counter or a slot written by two of them needs its own care.
`[ev: code javax/baja/util/BThreadPoolWorker.java:14-70]`
`[ev: code javax/baja/util/ThreadPoolWorker.java:9-48,134-165]`

- `Worker.timeout` defaults to 0, and a timeout of 0 waits until an item arrives (`Queue.dequeue(int)` does the same);
  the template's queue keeps that rule.
- The `Worker` thread is a daemon thread, and its loop catches every Throwable an item throws and prints it to the
  console only, so an error that matters is handled and logged inside the item.
- `capacity` is read at `started()`; `Queue`'s own maximum cannot be changed after construction, and neither can the
  template's.
- A station restart is the only way to pick up a change to the class: the thread and the queue belong to the running
  component.
