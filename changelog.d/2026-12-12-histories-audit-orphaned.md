### Added — mcp-n4 `n4_histories_audit` lists the histories no extension holds (#1295)

- `n4_histories_audit` adds `orphaned`: the histories stored on the station whose id no extension holds (enabled or not),
  `{id, records, last_record, source_path}`. One extra read, the `localHistory` spy page (the page `n4_station_health`
  `platform` reads; verified on 4.15.6.20, where `select id, source from history:HistoryConfig` at `history:` answers 404),
  gives the names from its links and the record counts from its table (a row only for histories opened since boot; else one
  `select count(*)`); each candidate costs a read of its newest record (`timestamp, value, status`), four at a time, at most 300. `source_path` is always null (the page does
  not carry it). `config_split_of` names the held id when the orphan is that id plus `_cfg<n>`, the old data an interval
  change leaves behind. `read_note` says why a read failed, with its field null. `orphaned_note` says an orphan counts
  against the history limit, that adoption by a new extension is silent, and that imported histories cannot be told
  apart on this page (there is no `imported_histories`). The finding is "orphaned", never "unused".
- Histories written by services (LogHistory, AuditHistory, SecurityHistory, batch job and vendor event histories) are not
  orphans: the page gives no record type, so a candidate whose newest record has no `status` (only trend records have one)
  goes to `service_histories` (`{id, records}` with `service_histories_note`), and one whose type cannot be told (no
  record, an odd status, a failed read) stays in `orphaned` with `read_note`.
- Capped at 100 like the other lists (`counts` holds the totals; a cut page sets `truncated`). When the check
  cannot be made (base below the whole station, a cut extension read, no station name, a forbidden, unreadable or empty
  page), `orphaned` and `service_histories` are null and `not_checked.orphaned` says why, never an empty list. The audit now also writes an
  `orphans` progress line, and `requests` counts the spy read.
- The `n4_histories_audit` description (`registry.json`, tools/list golden) and `mcp-n4-kit/README.md` describe it.
