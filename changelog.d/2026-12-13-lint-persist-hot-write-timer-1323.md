### Changed — lint-persist-hot-write: name the flags, WARN a persisted slot written on a timer (#1323)

- The `changed()` row now ends with the advice that fits a controller: flag a rebuildable slot `Flags.NON_CRITICAL` and
  a computed one `Flags.TRANSIENT`, never a setpoint (`types/logic.md`, the Non-Critical slot rule). Its goldens and
  `tests/lint-persist-hot-write.bats` are re-recorded for that one sentence; rows, lines and exit codes are unchanged.
- New WARN row: a persisted slot with neither flag whose setter is called from `do<Action>` of an action a
  `Clock.schedule*` call names at a literal interval under 60 s (`makeSeconds(5)`, `make(5000)`), or from a zero-arg
  method it calls. Each recorded change is a synchronous append to the DataRecoveryService store.
- Non-Critical, transient, an interval of a minute or more, a named or computed interval and a setpoint written by an
  operator action are clean. `// persist-timer-ok: <reason>` on the line above the setter call waives the row.
- Rule file `rules/persisthotwrite/timer.go`; `hotwrite.Prop` gains `NonCritical`; `linescan.LastName` is shared;
  `tests/lint-persist-hot-write.bats` PHW13; `types/logic.md` names the lint.
