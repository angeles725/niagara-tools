### Added — mcp-n4 storage head-room: a flash estimate and load findings in `n4_histories_audit`, the alarm database capacity in `n4_alarm_health` (#1191)

- `n4_histories_audit` adds a `storage` object. The extension read gets one more column, `changeTolerance.encodeToString`;
  nothing else is read except one slot load of the `SystemService` `model` (not counted in `requests`). `estimated_bytes` is
  the flash the enabled numeric histories capped by record count would take, computed from each capacity by the vendor
  formula `1664 + ceil(capacity / 340) x 4096` (block 1463 §1463.3): 500, 340, 341 and 8 640 records give 9 856, 5 760,
  9 856 and 108 160 bytes. The reply says `basis` "computed ... not measured" and that the formula is for numeric records;
  the real file sizes and the free flash are not read. Capacity `0:0`, byte capacities, zero or unreadable capacities go to
  `not_estimated`, boolean, enum and string histories to `not_numeric`; a history id recorded by two extensions counts once.
- `storage.cov_zero_tolerance` lists the numeric COV histories with `changeTolerance` 0 (every change is a record;
  `BNumericCovHistoryExt.java:99`), null with a note when the station sends no such column. New argument `min_interval`
  (`30s`, `5m`, `1h`, `1d`): `storage.fast_interval` lists the interval histories faster than it, and is empty without it.
  On a JACE-9000 `storage.vendor_limit` sets the estimate against the vendor's recommended 10 000 histories of 8 640
  records, labelled as a recommendation.
- `n4_alarm_health` adds `db` `{records, capacity, fraction, capacity_source}` from one slot load of
  `Services/AlarmService/alarmDbConfig` and one `select count(*)` over `alarm:`, and `warning` from 90 % full (the file
  database defaults to 500 records, at most 250 000, and trims the oldest when full). A capacity or count that cannot be
  read leaves `db` null with `db_note`. A load that leaves the capacity slot out of a `FileAlarmDbConfig` reads as the
  declared default 500 (`capacity_source` says so).
- If the station refuses the extension select with the `changeTolerance` column, the original 9-column select is rerun once (counted
  in `requests`); `storage.cov_zero_tolerance` is then null with a note, and every other field of the audit is unchanged. The
  `SystemService` load is not in `requests`; `storage.notes` says so.
- Not verified on a station (live check pending): a `changeTolerance` column over every `history:HistoryExt` type (the fallback covers a refusal), the
  `model` text of a JACE-9000, the alarm database configuration type name and its omitted default.
- Registry descriptions, the `n4_histories_audit` and `n4_alarm_health` tools/list goldens and `mcp-n4-kit/README.md` describe it.
