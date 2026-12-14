### Added — the dashboard scaffold carries the server-side history range allow-list (#1356)

- `scaffold-module --type dashboard` emits `ux/route/HistoryRange.java` (Java 8, no Baja types): `1h`, `6h` and `24h`
  are the only ranges, an exact match; `millis(key)` is the length or `REJECTED`, `badRequestText()` is the plain 400
  text. `HistoryRangeTest` (pure JUnit, `run-pure-test.sh`) pins it; the module map lists both files.
- `types/dashboard.md` points at it from the range-choice rule.
- Not done: the alarm `msgText` formatting through `BFormat` stays a guide rule; it needs the Baja API and no scaffold
  route reads alarms. The guide part and the `history-no-refresh` row shipped in #1513 and #1519.
