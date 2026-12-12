### Changed — mcp-n4 `n4_copy_component` and `n4_replicate_points` say a copied history extension arrives disabled with no id, and flag the id that would collide (#1298)

- For each history extension inside what is copied (a `*HistoryExt` type), the plan notes that it arrives disabled with
  no id: `enabled` and `historyConfig/id` are default-on-clone, which a copy skips, so nothing is recorded until it is
  enabled. A station whose `enabled` slot is not default-on-clone gets a note that the copy carries its value instead.
- The id the extension's `historyName` would resolve to for each copy (its name and target folder) is compared with the
  ids the station holds, one `history:HistoryExt` BQL read, the check `n4_add_history` makes. A held id is flagged
  `will_collide: /<station>/<name>` with the extension that holds it: enabling the copy faults it `Duplicate history id`
  and it records nothing. A literal `historyName` is flagged on its own. The plan says it cannot see an orphaned history
  of that id (enabling would adopt it).
- Read-only: no token change, nothing journaled; the extra read is made only when a copy holds a history extension, and
  a read that fails is a note, not a refusal. The execution, the slots left out by flag and the read-back are unchanged.
- `n4_copy_component` now plans with the session (`PlanWith`) to know the station name.
- Not in this change: the lab proof on 4.14.0.162 (gap B1485-G3: whether the station's add keeps the copy disabled).
