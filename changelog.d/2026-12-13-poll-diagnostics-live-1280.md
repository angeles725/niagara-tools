### Fixed — mcp-n4 `n4_poll_diagnostics` read on a 4.15.6.20 station (#1280)

- The nine counters of a Modbus TCP network page, the six headers of its Device Transaction Info table and the monitor
  page's "Pingables currently failing" table read as the code names them. The monitor lists a pingable only after a ping
  failed (every 5 minutes by default), and its note now says so instead of "not seen with a failing device".
- The BACnet poll service page is `bacnetComm/network/ipPort/pollService` (the port slot was unknown); its note and
  the README say so. Reading its poll lists, `splitCount` and the device pages stays out of this version.
