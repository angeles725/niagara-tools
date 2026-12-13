### Added — mcp-n4 new `n4_history_import_audit`: history imports that are overdue or were skipped (#1225)

- `n4_history_import_audit(base, max_age, limit)` is read-only (no plan, no token, nothing journaled; it never invokes
  `execute`). It lists the `niagaraDriver:NiagaraHistoryImport` rows with `enabled`, `status`, `state`, the trigger as
  the station prints it, `last_attempt`, `last_success`, `last_failure`, `fault_cause` and the age of the last success
  against the station's own clock.
- Flags: `never_succeeded`, `failed_last` (the last failure is later than the last success), `station_down` (the owning
  NiagaraStation is down now) and `overdue`, only when `max_age` is passed (no default: triggers are not parsed). The
  flagged imports come first.
- A trigger that fires while the station is down is dropped, not retried, with no fault: the note says so. One BQL for
  the imports and one for the stations; a failed import query is `not_checked`, never an empty list.
- Fake station only; refs #1225, not closed: not run on a station with history imports, so the type name, the columns
  and the printed trigger are unconfirmed on 4.14.0.162.
