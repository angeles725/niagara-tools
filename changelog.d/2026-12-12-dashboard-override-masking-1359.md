### Added — `types/dashboard.md`: an override slot is masked only by an active level 1..7 (#1359)

- The write-path list states the rule (the native Override writes level 8, so a schedule or logic on `in16`, or any level 9..16, never masks it; a Set write keeps its own rule, any active level 1..15), gives one pure helper `masksCommand(isOverride, activeLevel)` for every write target, names the cases to test (levels 1, 7, 8, 9 and 16, both kinds) and says the operator never sees a priority number or the word «masked».
- Pins: `tests/dashboard-frontend-patterns.bats` (MK1-MK4).
