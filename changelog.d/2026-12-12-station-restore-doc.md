### Added

- `BUILD-LOOP.md` § station-pull: "Restore a station-pull archive" lists the steps to bring a `station-pull.sh` archive back as a station: extract under the stations directory (never over an existing station: move it aside first, no `unzip -o`), rename, what the archive leaves out (history, alarms, `*.hdb`/`*.adb`, backups) and how to restore it, the ports and drivers to disable before the first start on another host, and the `lab-station.sh start` + `*** Station Started` check (issue #1182).
