### Added — lint-backup-excluded-names and the restore-survival checklist (#1306)

- New `toolbelt/lint-backup-excluded-names.sh [--strict] <src-root>` (WARN, advisory; issue #1306): in a class that works
  on station files, WARNs a string literal whose file name contains `backup` (any case), ends in `.hdb`, `.adb` or
  `.lock`, starts with `console.` or `config.bog.b` (`excluded-name`), and a literal under `file:^^history`, `alarm`,
  `webFileCache` or `dataRecovery` (`excluded-folder`). `file:^` is the shared folder and is no row. A name built at
  run time is not judged. `// backup-excluded-ok: <reason>` above waives a row.
- `types/logic-authoring.md` gains "A module that keeps data must survive a restore": five questions (the name, the
  four folders, exportable keyring aliases, the operator's list of values to enter again, nothing in a `!` folder or
  `~daemon`), each with its platform line and an observable check. `types/logic.md` now cites the code line for
  `*backup*` instead of the inferred mark; whether the match ignores case stays the one inferred part.
- Not closed: the lab proof of the case question (one file named with `backup` listed or not by the BackupService
  page) needs a station.
- Shared: `linescan.StationFile` (the station-file anchor, also used by `lint-power-safe-write`). Rule package
  `rules/backupexcluded`; `tests/lint-backup-excluded-names.bats` BEN1-BEN3.
- `report-module` runs `lint-backup-excluded-names` (WARN rows relayed, no verdict row) on every artifact's `src/`.
