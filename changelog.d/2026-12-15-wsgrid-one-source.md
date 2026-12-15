### Changed — WsGrid has one source in kit-common

- `WsGrid` and `WsGridTest` move to `templates/kit-common` (kitCommon-rt). `templates/ws-placement` and the
  dashboard-login setup activator import it from there; the dashboard-login copy and its test are gone (#1548 item 8).
- The DLT9 drift test between the two copies is removed: there is nothing left to compare.
- `run-pure-test` puts `templates/kit-common`'s kitCommon-rt sources on the source path of a kit template that is
  itself the part dir (templates/ws-placement), so the template's pure tests compile against the one grid.
