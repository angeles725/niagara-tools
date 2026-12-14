### Fixed — mcp-n4 `n4_station_health` poll=true no longer warns on a bucket with no points (#1188)

- Read on a 4.15.6.20 station: a scheduler that has not polled answers every cycle time `average = 1009ms`, because an
  empty bucket counts one cycle per second, so a 1 s fast rate "was exceeded" on a network that polls nothing.
- The poll select now also reads `fastCount`, `normalCount` and `slowCount` (`current=<n> average=<m>`); each cycle
  entry gets `current_count`, and a cycle time is compared with its rate only when `current_count` is above 0.
- A count the station did not give (`-`, an empty cell) is `null` and raises no warning. The columns of the poll and
  tuning selects and `proxyExt.tuningPolicyName` answered as the code assumed; the README live-check rows say so.
