### Fixed — mcp-n4 `n4_restart_state_audit` reads the one-shot class and the real lead-lag slots (#1222)

- Read on a 4.15.6.20 station: `in` is a word of BQL, so `select slotPath, in from kitControl:OneShot` was answered
  HTTP 400 and the one-shot class was always `not_checked`. The select list now sends `in` quoted (`"in"`), which the
  station answers with its rows; the other selects are unchanged.
- A `kitControl:LeadLagRuntime` has the outputs `outA` to `outJ` and one `feedback` input, not `out<N>` and
  `feedback<N>`, so check d never fired on a real station. It now reads `out<letter>` against `feedback`; a layout with
  numbers still reads `out<N>` against `feedback<N>`.
- The README and the reply's `live_check` say what was read: the types and the other slot names exist.
