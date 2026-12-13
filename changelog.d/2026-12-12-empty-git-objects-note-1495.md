### Added

- `BUILD-LOOP.md` § 7 Shared host (under "Disk at round close") names empty loose git objects left by a `git add` on a full or interrupted disk (`object file … is empty`, `loose object … is corrupt`), the `find "$(git rev-parse --git-common-dir)/objects" -type f -size 0` check and the way out (free the disk, delete the named files, `git fsck`, re-add from the work tree). The opt-in `host-budget --git <dir>` row is Go code and remains (issue #1495).
