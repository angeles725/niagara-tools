### Fixed — mcp-n4 `n4_health_snapshot` and `n4_health_diff` read on a 4.15.6.20 station (#1196)

- A snapshot of the lab station took 51 values (system 6, capacity 6, platform 26 with the filesystems, engine 13), none
  `not_read`; `uptime_s` came from the `sysInfo` ticks. Two snapshots a second apart diffed to the 11 values that moved.
- The README and the tool description no longer say the slot names and page layouts were unconfirmed. Not checked: a
  restart between two snapshots (fixtures only) and 4.14.0.162. The filesystem figures are in the snapshot; the poll
  statistics are not.
