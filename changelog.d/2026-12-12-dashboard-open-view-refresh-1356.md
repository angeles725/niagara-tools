### Added — `types/dashboard.md`: what an open dashboard detail view refreshes while it is open (#1356)

- New subsection "Open detail view" in `build-n4-module-kit/types/dashboard.md`: history charts re-query on a 30 s timer only while the view is open and the tab visible, never two requests in flight and no query on another view; the 1 h / 6 h / 24 h range choice is validated against a server allow-list; alarm `msgText` goes through `BFormat` against the `BAlarmRecord` (raw text only if formatting fails); a field the equipment type never has is hidden, not drawn as unlinked.
- Not done here: the optional check for a chart fetch with no refresh path (a later `rc-scan.sh` row; no lint reads the rule yet). Pins: `tests/dashboard-frontend-patterns.bats` (OV1-OV6).
