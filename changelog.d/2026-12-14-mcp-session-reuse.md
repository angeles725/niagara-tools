### Fixed — mcp-n4: one login per session, session loss retried inside sections, security timeouts count (#1536)

- The station client keeps the station's session cookie and its keep-alive connections. Five Basic requests with
  no cookie wrote five `Login` rows on the lab station; a burst of six calls wrote 28 before and 1 after.
- A re-login happens only after a 401 or when the station forgot the session.
- `failsCall` (readtools) is the one rule for a load error that must not be folded into a section or a note: an
  AuthError and "Could not find Server Session". `sectionError` and the loads of audit_override, security_policy,
  users_audit roles, job_leftovers, poll's clock and the batch loads of tags and users use it, so the reconnect
  and the one retry of the server apply to `n4_power_loss_readiness`, `n4_backup_preview`, `n4_restore_facts`.
- `n4_read_audit history=security`: `timeouts` is 0 when no record matches (the station answers an empty count
  with a header and no row), not null with "no whole number".
- Not done: the SEVERE `Request: API @ ...` box-log records were not counted after the change.
