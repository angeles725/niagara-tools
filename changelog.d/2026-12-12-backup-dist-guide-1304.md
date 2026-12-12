### Fixed — `types/distribution.md` § 12: what a backup `.dist` holds, what opens its passwords, how it is restored (issue #1304)

- The Backup `.dist` row no longer says the file holds histories and alarms: an online backup leaves them out
  (`*.hdb`, `*.adb`, the folders `history` and `alarm` are in the default exclude lists), only an offline backup keeps
  them; the row lists what the file does hold (station folders, daemon, etc and platform settings, the keyring's
  exportable keys, platform accounts, the exact version list) and what it does not (module jars, OS, machine key).
  The same wrong list in the `BUILD-LOOP.md` pre-deploy gate 2 is corrected.
- The "restore is a station operation" paragraph is replaced: a restore runs through the platform daemon (Distribution
  File Installer, `plat backupinstall`, a provisioning restore job); the station's own `restoreFiles` runs inside a
  running station on its own host and cannot rebuild a bare host.
- The "decode only with the matching keyring" claim is replaced: the bog's passwords are re-encrypted under the file's
  passphrase and the exportable keyring keys travel in the file; the non-exportable keys of the source host do not. The
  effect on a Platform Account Recovery, on a module's own non-exportable keys and on the Windows account natives stays
  marked `[INFER]`; nothing was rehearsed on a station.
- New "Save before the backup" paragraph: the BackupService never saves; Backup Station does, a provisioning backup
  does not.
- `corpus-index.md`: a row for block B1486. Evidence: corpus B1486 §§ 1486.2 to 1486.5.
- Pins: `tests/kit-distribution-backup-pins.bats`.
