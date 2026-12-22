### Fixed — moving a defect into a private method no longer hides it from seven checks (#1800)

- `lint-post-permission`, `lint-niagara-rpc`, `lint-context-unused`, `lint-async-blocking`, `lint-servlet`,
  `lint-platform-call` and `lint-persist-hot-write` follow a call one level into a private method of the same class, and
  the row names that method with the one that calls it. Where the check is about a permission or a cadence, one that
  comes before the call still protects the method. Rows of `lint-persist-hot-write` that already came from a called
  method now name it too.
- `lint-async-blocking` counts a `TimeUnit.<unit>.sleep(...)` and a `get()` on a declared `Future` as a wait.
