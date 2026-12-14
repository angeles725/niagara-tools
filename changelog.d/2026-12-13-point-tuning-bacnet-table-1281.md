### Fixed — mcp-n4 `n4_point_tuning_state` reads the BACnet rows from their own table (#1281)

- Read on a 4.15.6.20 station with `n4_spy_page`: the page of a BACnet proxy extension prints `lastWriteLevel`,
  `lastReadError`, `subState` and `prioritizedPV` in a second table, `BacnetProxyExt`, after the Properties table. The
  reader took the `ProxyExt` table only, so `bacnet` was always `null` on a real BACnet page.
- It now reads both tables; the level and the sub-state print as plain numbers (`0`) and `prioritizedPV` as `true`.
  A Modbus page still has `bacnet: null`. `lastWorking` prints `true {ok} @ def` there, which stays a note.
- Still unknown: the meaning of each `tuning.state` word beyond `{down}` and `{down disabled desiredSub}`.
