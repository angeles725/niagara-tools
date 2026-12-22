### Fixed — `ng-deploy` installs only the jars it built and verified, and a refused run costs no backup (issue #1822)

- A jar of `build/libs` that another run or a rewrite changed after the build is exit 40 naming it, before the station
  changes. A `GRADLEW_PATH` of another module root than the one the run is started in is exit 10.
- Every refusal known in advance comes before the backup; older backups are purged only after a deploy that went
  through, and an archive takes its name only when complete. A purge that fails is now a WARN with exit 0: exit 21 is
  gone.
- `--full-backup` of a linked modules folder archives the files, without the lock file. Restore it with
  `--strip-components=1` into `STATION_MODULES_DIR`.
- After a killed run, the first refusal names the station's leftover too, and `--mode B` puts back or refuses a jar a
  killed probe left aside.
- Behaviour change: `--env-file` naming a file that does not exist was accepted (exit 0 when the environment had the
  settings); it is now exit 10. An absent default `.env.local` and `/dev/null` are still accepted.
- A rollback names the jars the station did not hold, a failed record write keeps the old `.last-deploy-sha`, and a
  `_backups` that cannot be made is an ERROR line.
- `build.sh` and `n4kit --plan-json` report a part they cannot read (exit 10; finding `input.unreadable`, exit 2),
  never as missing or a scaffold.
