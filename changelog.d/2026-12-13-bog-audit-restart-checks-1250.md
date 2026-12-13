### Added — bog-audit CHECK22-24: three restart checks beside CHECK11 (#1250)

- `bog-audit.sh`: `CHECK22 min-off-on-start` (WARN) lists a `BooleanWritable` fed by an own-module output with a
  non-zero Min Inactive Time and Set Min Inactive Time On Start false (a writable with no minimum time is not a row).
  `CHECK23 nrio-write-on-start` (WARN) lists such a writable under an NRIO network whose tuning policy (the proxy
  extension's `tuningPolicyName`, default `defaultPolicy`) has Write On Start false. `CHECK24 saved-down` (INFO) lists
  each component saved with `health.down` true: the up write, not the start write, applies after a restart.
- A slot absent from the file is read as its code default (false, zero). WARN and INFO rows never fail the run: the
  exit contract is unchanged. The checks are in the script header and the skill launcher line.
- `types/logic-authoring.md` lists the three rows beside CHECK11 and the Write On Up warning; `tests/bog-audit.bats`
  BA16-BA18 and `go/internal/bogaudit/testdata/truth-restart-*.txt`.
