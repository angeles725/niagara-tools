### Added — mcp-n4 `n4_hvac_faults`: valve and damper rules, command against feedback, limit, leak (#1232)

- `command_feedback_mismatch`: feedback differing from the command by more than `max_difference` (numeric pair) or
  disagreeing with it (boolean pair, no `max_difference`) for `min_minutes`. A numeric pair without it is refused.
- `output_at_limit`: the output at or beyond `at_least` (or `at_most`) for `min_minutes`.
- `leak_when_closed`: valve at or under `closed_at_most`, past `settle_minutes` after closing, with the temperature
  across the coil still over `max_delta`; optional `fan_history`. A lead: a wrong sensor gives the same finding.
- Read-only; every threshold is required with no default; an unreadable history makes the rule `not_checked`.
