### Fixed

- `toolbelt/station-pull.sh` checks a `plat flist -recurse` row that names a directory at exactly that relative path: another copied file of the same name (even with the same CRC), or a deeper path with the same tail, no longer satisfies a missing `x/config.bog` (issue #1172). A row with a bare name still falls back to matching by file name, and the summary line now counts those as `byname=N`.
