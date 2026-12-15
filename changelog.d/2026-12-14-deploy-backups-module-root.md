### Changed — ng-deploy keeps `_backups/` in the module root and prints its absolute path (#1566 C10)

- `_backups/` was relative to the directory the deploy ran from; it is `<module root>/_backups` now (the directory of
  `GRADLEW_PATH`, where the scaffold's `.gitignore` lists it), and every `backup:` line, the `tar` call and the purge
  use the absolute path, however `GRADLEW_PATH` is spelled.
- A run from another directory no longer scatters backups or purges the wrong ones. Backups an older version wrote
  under the old directory are not looked at (move or delete them).
- `.last-deploy-sha` stays in the working directory. `usage.txt` and BUILD-LOOP § 6 say so.
