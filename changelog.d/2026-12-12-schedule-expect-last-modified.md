### Added — n4_set_schedule `expect_last_modified`: refuse the write when the schedule changed since the caller read it (#1332)

- New optional argument `expect_last_modified` (the string `n4_read_schedule` returned as `last_modified`). The plan compares
  it with the schedule's `lastModified` as just loaded, after validation and before the first set; a different value
  refuses with `stale_schedule`, naming both values, with nothing sent, no token consumed and no journal entry. The dry run
  reports the same comparison. The check narrows the window and does not close it (check and write are two steps), and a
  change by a path that does not move `lastModified` is not seen. A trigger schedule has no such slot and is refused
  with the argument.
- An executed `n4_set_schedule` returns `last_modified` as the read-back saw it, so a second write can be chained.
- The live check that a BOX set of a day moves `lastModified` is still to be run on a lab station (README).
- Test support: the fake station of the black-box tests now moves a schedule's `lastModified` when a write reaches it, as
  the station's `modified()` does (the live check above is what confirms it for a real station).
