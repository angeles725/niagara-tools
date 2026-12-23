### Fixed — deploy, backup and snapshot data-safety bugs

- `ng-deploy.sh`: closing the terminal (SIGHUP) puts the station back and releases the run lock, as SIGTERM does, and exits 129. A run started under `nohup` still ignores it.
- `station-pull --local`: a symlinked file is copied into the archive by its content. A symlink that cannot be (a missing target, a directory, a device) now fails the run and names it, unless the exclusions leave it out.
- `ng-deploy.sh`: an archive that `tar` did not finish is removed, so it no longer pushes a good backup out of the `KEEP_N` set.
- `station-snapshot.sh`: an out dir that is, contains or lies inside the station dir once symlinks are resolved is refused (exit 3), as is a link in the out dir that leads into the station. This includes `.` run from the station's parent.
- `station-snapshot.sh`: when `manifest.json` cannot be written, the run exits 1 and no longer says it was written.
- `mirror-niagara-home.sh`: rebuilding a mirror keeps the replaced jars in `.mirror-replaced/`.
- `live-write-check.sh`: fixed a data race between the interrupt handler and the cleanup.
- `station-pull --local`: a station directory that is a symlink is resolved and backed up.
- `ng-deploy.sh`: glob characters such as `[` in a path are read literally, so the backup purge and the lock sweep no longer delete another directory's files.
