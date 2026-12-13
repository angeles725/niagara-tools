### Added — mcp-n4 new `n4_poll_diagnostics`: scan numbers, message counters and failing pingables per network (#1280)

- `n4_poll_diagnostics(network, window_s)` is read-only (no plan, no token, nothing journaled): per driver network the
  `tuningPolicies` scan numbers as printed, the Modbus or basic message counters and device transaction table, and the
  failing pingables of the monitor page. At most three spy GETs per network, one query to list the networks.
- A cell the page does not print is `null`, so are `NaN` and `Infinity`, and a disabled network gives `null` counters
  with a note, never 0. A refused page leaves its item in `not_checked` (a 403 needs a super user), the rest unchanged.
- `window_s` above 0 reads the network pages twice and returns `counters_delta` and `devices_delta`.
- Not in this version: the BACnet poll lists and device timeouts (the port slot name was not seen); named in the reply.
- Fake station only; refs #1280, not closed: the BACnet part and the lab proof on 4.14.0.162 are not done.
