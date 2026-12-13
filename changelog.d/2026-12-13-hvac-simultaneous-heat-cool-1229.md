### Added — mcp-n4 new `n4_hvac_faults`, rule `simultaneous_heat_cool`: heating and cooling both open (#1229)

- `n4_hvac_faults(rules, period | start/end, max_rows, limit)` is read-only (no plan, no token, nothing journaled) and
  built like `n4_refrigeration_faults`: the caller names the histories, every threshold is required with no default.
- `simultaneous_heat_cool` lists each period in which the heating and the cooling signal were both above
  `min_open_pct` for at least `min_minutes`, with start, end and the mean of each signal; a sample holds until the next.
- Optional `fan_history` and `occupied_history` gate the rule: a gate that is off, or has no value, gives no finding.
- A history that cannot be read makes its rule `not_checked`, never clean; a period open at `end` is cut there.
- Pure analysis over the history read `n4_refrigeration_faults` already proved live; tested on fixture histories.
