### Fixed — mcp-n4 `n4_unaudited_sources` reads the user extension's real sync slot (#1218)

- Read on a 4.15.6.20 station with a user extension made under a folder and rolled back: the slot that turns the user
  sync from the remote station on is `syncInEnabled`; there is no `syncIn`, so the select answered NULL on every row and
  `user_sync_in` never listed anything. The group now selects `syncInEnabled`.
- Confirmed live: every type name exists (a missing type answers HTTP 404, reported `not_checked`), `cleanupExpiredEvents`
  is a slot of the schedules, their events are the children of `schedule/specialEvents`, and the links into actions of
  the station (alarm escalation, `updateProperties`, `handleUserEvent`) are listed as actions.
