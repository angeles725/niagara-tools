### Added — `types/dashboard.md`: override durations like the Workbench dialog, inside `maxOverrideDuration` (#1358)

- The write-path list offers the Workbench set (until removed, 1 min, 15 min, 30 min, 1 h, 2 h, 3 h, custom hours/minutes), limited by the point's `maxOverrideDuration`: longer choices hidden, the cap itself offered last, «until removed» refused under a cap, the custom entry bounded.
- The server accepts any duration from 1 s up to the cap (or a documented ceiling when there is no cap), not a fixed list, and refuses the rest with a plain message; the bound cases to pin are listed. The kit has no write-form template, so the module's tests carry them. Pins: `tests/dashboard-frontend-patterns.bats` (OD1-OD4).
