### Added — `n4_set_schedule`: `verify_audit` lists the audit rows the write left, and says what their absence proves (#1338)

- New arguments `verify_audit` (default false) and `audit_limit` (default 100, 1 to 1000). With `verify_audit: true` the executed reply adds one read-only request after the write, the read-back and the settle poll: `n4_read_audit`'s read with `target` the schedule, `user` the session's account and `start` the moment the plan was made. The reply carries `audit_found` `{history_id, target, user, since, rows, row_count, truncated, limits}`; an empty history gives `rows: []` and the same `limits`.
- `limits` says: no rows proves nothing (the history keeps 500 records by default and rolls; a write path with no user in its Context writes none), rows from another path are not claimed, and rows found show who wrote, not that nobody else's change was lost.
- A failed audit read gives `audit_found: null` and a note, and never fails the write. The dry run reads nothing and its plan says the audit will be read. Without the argument the reply is unchanged.
- `bql.AuditRecordFields` is now the one list of the audit record columns (`n4_read_audit` uses it too).
- Not run on a station: the rows one BOX set of a whole day leaves (gap B1490-G5). The README records what the editor's save was seen to leave and keeps the BOX path as inferred.
