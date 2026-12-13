### Added — mcp-n4 new `n4_restart_state_audit`: the objects that act differently after a station restart (#1222)

- `n4_restart_state_audit(base, limit)` is read-only (no plan, no token, nothing journaled). It counts latches,
  counters, one-shots, lead-lags, sequences and BooleanWritables with their restart class, and lists four findings with
  the sentence on what the restart does and its block section.
- Findings: an edge object whose input is true now and whose `out` feeds an action, a writable input or a counter; a
  latch whose `out` feeds an alarm extension or a command; a BooleanWritable with a minimum off time and
  `setMinInactiveTimeOnStart` false; a lead-lag output in use with its feedback unlinked.
- The summary reads "N object(s) to review before a restart": nothing is called a fault. One BQL per type and one link
  scan; a type with no rows is count 0, a refused read is `not_checked`, never 0, and the other classes are still
  answered.
- Fake station only; refs #1222, not closed: the kitControl type names and the slot names (`countUp`, `clock`,
  `minInactiveTime`, `out<N>`, `feedback<N>`) come from the class names and are not confirmed on 4.14.0.162. The README
  carries the live-check note.
