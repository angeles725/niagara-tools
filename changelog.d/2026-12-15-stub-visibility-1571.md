### Fixed — distinguish an unavailable stub compile from a pass (#1571)

- `ci-local --changed` now prints `NOT AVAILABLE` instead of `PASS` when `stub-compile` could not run. The
  `unchecked skip:` hint remains, and `KIT_REQUIRE_STUBS=1` still makes missing stubs a failure. BUILD-LOOP §5
  points to the setup and rerun instructions in `build-verify.md`.
