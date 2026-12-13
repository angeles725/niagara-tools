### Added — bog-audit CHECK21 history-volume, and the history and alarm volume budget in the guides (#1211)

- `bog-audit.sh`: new `CHECK21 history-volume` (WARN, reads the file only). A numeric COV history with
  `changeTolerance` 0 (the default: every change is a record) is listed; one at 0.5 is not. New option `--controller`
  (the station runs on a controller): a history with unlimited capacity (`0:<max>`) is listed too. A slot absent from
  the file is read as its code default. A clean bog gives no row; the exit code is unchanged (WARN never fails).
- `bog-audit` reads a value nested in a composite child (`historyConfig/capacity`) into a new `nested` map of the
  component; the existing checks do not read it. The usage line gains `[--controller]` (its goldens re-recorded).
- `types/platform.md`: the flash formula `1664 + ceil(capacity / 340) x 4096` and the JACE-9000 limit of 10 000
  histories of 8 640 records, next to the existing prose on COV tolerance (block B1463 §1463.3).
- `ORCHESTRATION.md` § 3.b item 17 (a history or alarm extension added per instance: count x capacity x interval,
  flash bytes, history limit, tolerance); `skill/SKILL.md` names it in step 1c and lists it in "Steps no tool checks"
  as judged by the reviewer; the launcher line reads CHECK1-CHECK21.
