### Added — mcp-n4 `n4_hvac_faults`: rules `hunting` and `setpoint_never_resets` over one history each (#1231)

- `hunting`: each consecutive window of `window_minutes` in which the output moved over at least `min_span` and
  reversed direction at least `min_reversals` times, counting only changes over `deadband`; with span and reversals.
- `setpoint_never_resets`: one finding or none for the period: the setpoint stayed within `max_setpoint_span` while the
  load moved over at least `min_load_span`. A lead, since a fixed setpoint can be the design.
- A window or history with too little data is listed under `insufficient_data`, and the summary says it is not a
  clean result. Every threshold is required with no default; an unreadable history makes the rule `not_checked`.
- Read-only; no tuning advice and no judgement of the reset sequence.
