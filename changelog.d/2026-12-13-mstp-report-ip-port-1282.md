### Fixed — mcp-n4 `n4_mstp_report` no longer fails on a BACnet network that has only an IP port (#1282)

- Read on a 4.15.6.20 station: `bacnetComm/network` holds the port `ipPort` and also `routerTable` and plain slots
  (`routingEnabled`...), none of which has a `link` child. The reader took the type of `<child>/link` of every child and
  dereferenced a missing node, so the tool answered `internal error (Exception)` for any station with a BACnet network.
- A child with no `link` is skipped; an IP port is not listed (the tool is about MS/TP) and the report says no MS/TP port.
- Confirmed live: `networkNumber`, `status` and `faultCause` are slots of the port, and a BACnet/IP device address prints
  `1:<ip>:<port>` (counted in `devices_not_mstp`). The MS/TP link slot names stay unconfirmed: no MS/TP port here.
