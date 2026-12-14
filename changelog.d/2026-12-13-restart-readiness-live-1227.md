### Fixed — mcp-n4 `n4_restart_readiness` read on a 4.15.6.20 station (#1227)

- The queries and the slots `proxyExt.tuningPolicyName`, `fallback`, `in1`, `in8`, `overrideExpiration` and
  `health.down` answer; a null input prints ` - {null}`, a set Fallback `On {ok}`, and the abstract
  `control:ControlPoint` select answers the writable-only columns `NULL` for a point that is not writable.
- Not seen: `enableCommLossDefaults` and `nrio:NrioModule` (the lab has no NRIO module; a select of it is HTTP 404).
  The reply's `live_check`, the README and the tool description say what was read.
