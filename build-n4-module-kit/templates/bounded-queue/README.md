# templates/bounded-queue

A `javax.baja.util.Queue` with a size and a stated answer for a full queue: drop the new item, drop the oldest, or
hand the item back to the caller. There is no `scaffold-module.sh --type` for it: copy the files into a module made
with `--type library`, as § Use says. This README is not copied. The guide side is `types/logic-authoring.md`
§ Provider-in-service pattern, the bullet "Give every queue behind a worker a size".

## What is in the module

| File | Role |
|---|---|
| `IngestQueue` | the adapter: a `Queue(n)` or `CoalesceQueue(n)` built with a size, `offer`, the counters, `queue()` for a `Worker` |
| `model/FullPolicy` | the three answers: `DROP_NEW`, `DROP_OLDEST`, `REFUSE` |
| `model/BoundedOffer` | applies one of them against a store and counts what was lost or handed back; no Baja import |
| `srcTest/.../model/BoundedOfferTest` | its pure JUnit test: each policy, the races, the counters, bad input |

## Why a size, and why a policy

`Queue()` and `CoalesceQueue()` with no argument hold `Integer.MAX_VALUE` items. Behind one blocked worker they grow in
the heap without limit, which is how the station's own alarm service fails: one shared worker over an unbounded
`CoalesceQueue`, so a recipient that blocks stalls all routing and the queue fills. `new Queue(n)` is the bound, and
`enqueue` throws `QueueFullException` at it. That exception is a signal, not an answer: somebody still decides
which item pays. `[ev: code javax/baja/util/Queue.java:22-38]` `[ev: code javax/baja/util/Queue.java:188-203]`
`[ev: corpus B667 §667.2]` `[ev: corpus B667 §667.3]`

| Policy | What a full queue does | Right when |
|---|---|---|
| `DROP_NEW` | the new item is discarded and counted in `dropped` | the oldest item is the one in use, or a retry will come |
| `DROP_OLDEST` | the oldest is discarded and counted, the new one is queued | the latest value wins (a stream of readings) |
| `REFUSE` | the item is handed back (`REFUSED`) and counted in `refused` | the caller can report it: a fault, an error to a user |

Never block the producer on a full queue (the producer is often the engine thread), and never answer with a larger
bound until a number says the bound was the problem.

**Details that the tests pin.** `Queue.dequeue()` with no argument never waits (it returns null on an empty queue), so
dropping the oldest cannot hang the producer. Between the failed add and the drop a consumer may have emptied the
queue (`dropOldest` finds nothing: the add is retried and counts nothing), and another producer may have taken the room
(the retry fails: the evicted item and the new one are both lost and both counted). `CoalesceQueue(n)` merges an equal
queued item first and throws only when it has to add an entry, so `coalescing(n, policy)` is the form for "the newer
request replaces the queued one". `[ev: code javax/baja/util/Queue.java:140-155]`

`toolbelt/lint-unbounded-queue.sh --strict` is clean on this source: both factories pass a size, and
`IngestQueue` has no constructor without one. The lint does not follow a queue to a worker in another file.

## Add to an existing module

1. Copy `ModuleA-rt/src` and `srcTest` into your module's `<Module>-rt/`.
2. Rename in the paths, file names and text: `com.example` (`com/example`) to your package group, `ModuleA` to
   `<Module>`, and the lowercase `modulea` to `<Module>` in lower case.
3. No type to register (`IngestQueue` is a helper class) and no gradle change: it needs only `:baja`.
4. Add to the table of `MODULE-MAP.md` in the module root (renamed as in step 2). The rows name the tests the map requires,
   and every class under `model/` keeps its own `<Class>Test`:

   | Concern | Part | Files | Tests | Change here when |
   |---|---|---|---|---|
   | ingest-queue | rt | ModuleA-rt/src/com/example/ModuleA/IngestQueue.java; ModuleA-rt/src/com/example/ModuleA/model/BoundedOffer.java; ModuleA-rt/src/com/example/ModuleA/model/FullPolicy.java | ModuleA-rt/srcTest/test/com/example/ModuleA/model/BoundedOfferTest.java; ModuleA-rt/srcTest/test/com/example/ModuleA/model/FullPolicyTest.java | the queue size, a full-queue policy or a counter changes |
5. Run `toolbelt/run-pure-test.sh --all <root>/<Module>-rt` (0 failures), then `toolbelt/report-module.sh <root>` (0 FAIL).

## Use

1. Add the files (§ Add to an existing module); a new module starts from
   `scaffold-module.sh <Mod> <out> --vendor <v> --type library`.
2. Build it where the worker is built (`started()`), and hand its queue to the worker:

   ```java
   ingest = IngestQueue.sized(200, FullPolicy.DROP_OLDEST);
   worker = new Worker(ingest.queue());          // Queue is a Worker.ITodo
   ```

3. Offer from the producer, and turn `REFUSED` into the module's own answer:

   ```java
   if (ingest.offer(new Invocation(this, action, arg, cx)) == BoundedOffer.Result.REFUSED) { /* fault the action */ }
   ```

4. Publish `ingest.dropped()` and `ingest.refused()` where an operator can see them (a TRANSIENT READONLY slot).

## Test it

`toolbelt/run-pure-test.sh --all templates/bounded-queue/ModuleA-rt` runs `BoundedOfferTest` and `FullPolicyTest` (9 tests). The adapter
needs a station: with the worker blocked, offer `capacity + 1` items and read the counter that the policy names.
`templates/background-worker` has a queue of its own (`BoundedWorkQueue`, `offer` and `poll`, one policy) for a
`BWorker`; this one keeps the stock `Queue` that `Worker` takes directly.
