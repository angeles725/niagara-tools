### Added — background-worker template, `--type background-worker`, lint-unbounded-thread (#1549)

- New `scaffold-module.sh --type background-worker` (and `templates/background-worker/`, Java 8): a `BWorker` over a
  bounded queue. The `submit` ASYNC action's `post()` queues `new Invocation(this, action, arg, cx)`, the work item
  that carries its Context into `doSubmit`; `started()` builds the queue and the `Worker` before `super.started()`;
  `stopped()` stops the thread, then closes the queue and counts what it discards. Slots `capacity`, `queued`,
  `dropped`, `processed`, `lastResult`; a `MANAGE_EXECUTION` request so the stop can interrupt the thread.
- `BoundedWorkQueue` is Baja-free (a refused item is counted, never blocks the producer) with 9 pure JUnit tests
  (`toolbelt/run-pure-test.sh`); the Baja adapter around it is thin. `tests/scaffold-module-background-worker.bats`
  BW1-BW8 pin the tree, `report-module --lint-only` clean (with and without `--with-doc`) and the doctrine.
- New `types/background-worker.md`: when to use a worker, a `BJob` or `Clock.schedule` (devguide `execution.txt`), the
  bounded queue and what a full queue does, the template's start and stop order, `BThreadPoolWorker`. A row in the
  skill's decision table.
- New `toolbelt/lint-unbounded-thread.sh [--strict] <src-root>` (WARN): `new Thread(`,
  `Executors.newCachedThreadPool()`, `newFixedThreadPool()` and `newSingleThreadExecutor()` in main sources.
  A `new Thread(` inside a `ThreadFactory.newThread(Runnable)` is no row; `// unbounded-thread-ok: <reason>` above
  the line or at its end waives one. Rule package `go/internal/lint/rules/unboundedthread` (8 golden cases),
  `tests/lint-unbounded-thread.bats` UT1-UT3, a `report-module` member (recorded goldens, 112 members).
- `scaffold-module` shares one overlay probe and message (`<name> template not found`) between the service and the
  worker; the service's text is unchanged.
