### Added — mcp-n4 `n4_audit_trail_health`: is the audit trail on, how much does it keep, and was it cut (#1192)

- New read-only tool `n4_audit_trail_health(gap_threshold="24h")`: no plan, no token, nothing journaled; BQL reads only. It reads
  `enabled`, `historyConfig.capacity`, `historyConfig.fullPolicy` and `lastRecord.timestamp` of
  `Services/AuditHistoryService` and of its `SecurityAuditHistorySource` (`select ... from history:AuditHistoryService`
  and `from history:SecurityAuditHistorySource` below `station:|slot:/Services`), then the count and the newest
  records (at most 5000) of `/<station>/AuditHistory` and `/<station>/SecurityHistory`.
- `findings`: `service_absent`, `source_absent`, `source_disabled`, `default_capacity` (`1:500` and roll, the type default
  of both histories) and `window` (newest minus oldest when a rolling history holds its full capacity: the time the trail
  really covers), `full_policy_stop`. Lists: `gaps` (more than `gap_threshold` between consecutive records),
  `out_of_order` (the note a clock set back leaves in `operation`), `clear_records` (`Invoked` with slot `Clear` or
  `Clear before <time>`, from the AuditHistory) and `empty_user`, each capped at 100 with `counts`.
- A value the station does not give, or a read that fails, is `null` with a note; the other items are still returned.
  The gap text says a quiet station also produces gaps, so a gap is a signal and not proof. The reply reports
  configuration and records and never says "compliant" or "not compliant".
- Not run on a station (live check pending, gaps B1471-G1, G2): the BQL type names, the `enabled` and `fullPolicy` cell
  text and the wording of the out-of-order note on another language. The slot paths come from the corpus code
  (`BAuditHistoryService`, `BSecurityAuditHistorySource`, `BAbstractAuditHistorySource`), not from a station.
- Registry entry, `tools/list` golden, `mcp-n4-kit/README.md` and `skill/SKILL.md` describe it.
