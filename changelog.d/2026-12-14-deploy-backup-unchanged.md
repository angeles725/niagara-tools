### Fixed — ng-deploy writes no backup when the station already holds the built jars (#1566 C1)

- Every jar of the mode in the station is byte-identical to `build/libs`: the copy replaces nothing, so the step prints
  `backup skipped: <dir> holds the jars of this build byte for byte (<jars>); the earlier backups are kept`.
- Repeating a deploy of the same bytes no longer pushes the pre-change backup out of the `KEEP_N` newest.
- A jar that differs, or one the station lacks, still gets the backup as before. `usage.txt` § Backups says so.
