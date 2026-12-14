### Fixed — mcp-n4 `n4_totalizer_audit` reads the slots a 4.15.6.20 totalizer really has (#1223)

- Read on a station with totalizers made under a folder and rolled back: the slots are `timeOfTotalReset`,
  `totalizationInterval` and `invalidValueFlags` (numeric), and `timeOfStateCountReset` and `timeOfActiveTimeReset`
  (discrete). The names the reader tried (`timeOfLastReset`, `lastReset`, `interval`, `invalidFlags`) do not exist, so
  every total, reset time and flag read null with a note.
- The station sends only the slots that were set; a slot at its default is now read from the type contract, as
  `n4_read_slots` does. The invalid flags are read as flag names, so `stale_is_integrated` fires for a default
  totalizer (`{disabled,fault,down}`).
- A discrete totalizer reports `state_count_reset` and `active_time_reset` in place of the one `last_reset`.
