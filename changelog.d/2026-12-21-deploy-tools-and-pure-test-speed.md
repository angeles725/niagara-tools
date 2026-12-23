### Fixed — `ng-deploy.sh` names a missing program before it writes anything (#1778)

- A run that executes `unzip` or `tar` and cannot find it now exits 10 naming the program, before anything is locked,
  built or written, instead of failing later with exit 50, 52 or 20. Only what the run executes is asked for: `unzip`
  unless `--no-deploy`; `tar` when there is a backup to write. No run needs `zip`.
- The stub-compile tests no longer fail now and then with "text file busy": their fake `javac` is written while no
  other test can fork.

### Changed — `run-pure-test.sh` with `NIAGARA_HOME` on a Windows drive is seconds, not minutes (#1748)

- javac took over a minute to open the jars of `modules/` on `/mnt/c`. They are now copied to
  `${XDG_CACHE_HOME:-~/.cache}/niagara-tools/pure-test` (about 500 MB for a 4.15 home) and compiled against there.
  The first run copies them and says so; a jar is copied again only when its name, size or time changes, and a copy that
  nobody used for an hour is removed when a newer one is made. Nothing is
  written under `NIAGARA_HOME`, and a home on a Linux filesystem is used in place as before.
