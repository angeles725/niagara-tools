### Added — `types/dashboard.md`: technician-first equipment view pattern (#1361)

- New section "Technician-first equipment view": one status sentence from real data (working fine / has an alarm with text, time and acknowledge / not communicating), a thermostat-style task card (room temperature, plain-words state, requested temperature in steps clamped to the point limits, the allowed range, one Save on the normal write flow), the equipment graphic kept visible, the chart and last changes beside it, everything else folded under «more equipment data» with its behavior unchanged, no emoji or gradients, colour only for state, the module's existing palette.
- Pins: `tests/dashboard-frontend-patterns.bats` (TV1-TV6).
