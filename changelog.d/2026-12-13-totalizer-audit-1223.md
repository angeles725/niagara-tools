### Added — mcp-n4 new `n4_totalizer_audit`: totalizers, their totals and the histories that read them (#1223)

- `n4_totalizer_audit(base, limit)` is read-only (no plan, no token, nothing journaled; nothing is reset or written). It
  lists the numeric and discrete totalizer extensions with `total`, `last_reset`, `interval`, invalid flags and
  `ea_time_update_interval`; a slot the station does not answer is null with a note.
- Findings: `rollover_set_on_totalizer_history` (a history of a point a totalizer feeds has a Min or Max in its
  `valueFacets`: a reset or a restore reads as a spike; check it, a real meter may wrap), `stale_is_integrated`, and
  `never_reset` as information only.
- Two BQL (one per type), one link scan and the loads of the first `limit` totalizers of each type. A type with no rows
  is count 0; a refused read is `not_checked`, never 0.
- Fake station only; refs #1223, not closed: the slot names and the place of the rollover (`valueFacets` with `min` and
  `max`) are not confirmed on 4.14.0.162. The README carries the live-check note.
