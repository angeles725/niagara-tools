### Fixed — concurrency lints that missed their own cases (#1565 D1-D5, D8)

- `lint-async-blocking` (D1): an ASYNC action is judged even when the class has a `post()`. A `post()` covers the
  actions it names (all of them when it names none), and only when it hands `Invocation` to an executor, so a second
  blocking action is a WARN.
- `lint-unbounded-queue` (D2): `Executors.newSingleThreadExecutor/newFixedThreadPool`, `new LinkedBlockingQueue()` and
  `LinkedBlockingDeque()` with no capacity, and any `new ConcurrentLinkedQueue` are rows, with no Worker needed.
  `fixtures/MinimalPan` `BPanOffload` now runs a bounded `ThreadPoolExecutor` over an `ArrayBlockingQueue` with an
  `AbortPolicy` (the scaffolded `--with-offload` part follows).
- `lint-timers` (D3): new WARN check `thread-name` for `new Thread()`, `new Thread(r)` and an `Executors` factory with
  no `ThreadFactory`, in a `B*` class (the check `types/logic.md` "Name every thread" owed). No new lint id.
- `lint-intrinsic-lock` (D4): new row IL4, a blocking call under a held lock (the `lint-async-blocking` list, plus
  `Future.get()`, `join()` and a `wait()` on another object); a lambda body and a nested lock are not read.
- `lint-subscribe-without-unsubscribe` (D5): subscribe and unsubscribe are paired per receiver, not per file;
  `.subscribe (` with spaces or a line break is read, and a method declaration is not a call. One row per receiver.
- `go/go-tool.sh` (D8): a build that raced a source edit is built under a private name and never deletes the shared
  binary another worktree may link to; only a build whose hash still matches is renamed into the cache entry.
- D6 and D7 (`mcpn4` session latch and token locks) stay open on their own branch.
