### Added — n4_set_schedule settles and reports the output after the write (#1336)

- An executed `n4_set_schedule` polls `last_modified`, `out`, `out_source`, `next_time` and `next_value` after the sets and the
  read-back, for at most `settle_seconds` (default 10, 0 to 30; one read per poll, 250 ms apart; the dry run never
  polls), until `lastModified` is later than the plan found and two consecutive readings agree. The reply carries
  `out_after` (the five values) and `settled` (true or false; a slow schedule is `settled: false` with its last
  reading, never a failure; a trigger schedule has no out: both `null`) and `last_modified_before`. `out_after` is a
  reading, not a proof of the rule's result.
- With `allow_expired` and `cleanupExpiredEvents` on, the plan and reply notes say the station is expected to delete the
  expired event, and a read-back that finds only those events missing answers `verdict: removed_by_cleanup`
  (with `removed_by_cleanup`) instead of `mismatch`.
