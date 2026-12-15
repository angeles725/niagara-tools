### Fixed — inventory snapshot test no longer assumes two snapshots land in different milliseconds (#1550)

- `blackbox` `TestInventorySnapshotsOfAnUnchangedStationDiffToEmpty` (failed once in PR CI, passed on retry): a snapshot
  name is `inventory-<station>-<UTC millisecond>.json`, made exclusively, so two snapshots in one millisecond collide.
- The `snapshotName` test helper now returns once the clock has left the millisecond of the name it made; the
  assertions are unchanged. Not reproduced locally in 700 runs (smallest gap between the two snapshots: 4 ms).
