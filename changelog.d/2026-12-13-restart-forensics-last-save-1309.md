### Fixed — mcp-n4 `n4_restart_forensics` reads the localized last-save time of the station (#1309)

- Read on a 4.15.6.20 station: the `stationManager` spy page has the row `lastSuccessfulSaveTime`, and it prints
  localized text with the zone name and no seconds (`13 dic 2026 23:11 CST`), not an ISO time. The reader took the ISO
  form only, so `last_save.time` was always `null` and `loss_window` was never computed.
- The text is now read to the minute in the offset of the station's own clock (English or Spanish month); any other form
  stays `null` with the note. SecurityHistory holds the operations `Startup` and `Shutdown` as the code assumed.
- SecurityHistory keeps 500 records and every login is one, so the `Startup` of the last boot rolled out within the hour
  on a station that was being read: an empty events answer now says the history may have rolled, instead of "the newest
  event is not a Startup".
