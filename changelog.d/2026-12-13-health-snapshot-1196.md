### Added — mcp-n4 `n4_health_snapshot` and `n4_health_diff`: compare health numbers before and after (#1196)

- `n4_health_snapshot(name)` stores the system, capacity, platform and engine numbers under a name in the state dir.
- `n4_health_diff(before, after)` lists only the numbers that changed, with the difference; counters are marked.
- A restart between the snapshots is reported; a number read on one side only is "not read", never a change to zero.
- Same store as `n4_behavior_snapshot`; no verdict. Fake station only: #1196 stays open (README: what to confirm).
