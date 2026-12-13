### Added — mcp-n4 `n4_hvac_faults`: economizer rules `economizer_not_used` and `mixed_air_out_of_range` (#1230)

- `economizer_not_used`: each period with outdoor air below `oat_below` and the damper at or under
  `damper_at_most_pct` for at least `min_minutes`; optional `cooling_history` and `occupied_history` gate it.
- `mixed_air_out_of_range`: each period in which mixed air was below the lower, or above the higher, of return and
  outdoor air by more than `tolerance`, with `max_excess`; optional `fan_history` gates it.
- Two histories are aligned by holding the last value; optional `max_gap_minutes` breaks a period at a gap instead of
  bridging it. Every threshold is required with no default; an unreadable history makes the rule `not_checked`.
- Read-only; a mixed-air sensor that reads wrong gives the same finding as a stuck damper (a lead, not a diagnosis).
