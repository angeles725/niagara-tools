### Fixed — mcp-n4 `n4_clock_check` read on a 4.15.6.20 station (#1284)

- The `sysInfo` time prints `13 dic 2026 23:11 CST` (a Spanish month name, no seconds) and the reader parses it: the net
  step read -2.5 s with a tolerance of 121 s, `stepped` false. The SystemService has the `timeZone` and `systemTime`
  slots as the reader names them.
- Not confirmed: the NTP service slots and the Time Synch audit record layout (the lab has no NTP service and no such
  record), and a real step (no lab clock was stepped).
