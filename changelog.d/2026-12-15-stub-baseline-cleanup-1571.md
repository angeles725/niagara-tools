### Fixed — remove stale Java compilation exceptions

- Tightened the local `stub-compile` baseline after slot generation was added (#1571). The 19 stale file entries,
  including `BModuleACleanup.java`, and a duplicate entry for `BMinimalPanOffloadTest.java` no longer mask regressions.
