### Fixed — a line break, a nested call or a static import no longer hides a defect from four checks (#1799)

- `lint-timers`, `lint-unbounded-thread`, `lint-arbitrary-ord` and `lint-bql-string-concat` read a call split over lines, a
  call inside another and a statically imported one as they read the plain form. A class that extends `Thread` counts as a
  thread, and a pool of `Integer.MAX_VALUE` threads as unbounded.
