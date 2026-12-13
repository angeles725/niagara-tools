### Added — mcp-n4 new `n4_point_tuning_state`: the tuning state of one proxy point from its proxyExt spy page (#1281)

- `n4_point_tuning_state(point)` is read-only (one GET, no plan, no token, nothing journaled): `write_pending`,
  `subscribed`, `read_age_s`, `write_age_s`, `last_working_age_s` (from `<n>ms` or `<n>sec`), `state` as printed.
- A BACnet proxy adds `last_write_level`, `last_read_error`, `sub_state` and `prioritized_pv`, as printed.
- Rows are read by name; an unknown row is ignored and the misspelt `tuning.wrieDesiredTicks` is never required.
- A point with no proxy extension, a 403 (spy pages need a super user) or a page without a ProxyExt table is
  `not_checked` with the reason, never a state. The ages do not replace `status` and `faultCause`.
- Fake station only; refs #1281, not closed: no BACnet page was fetched, and the lab restart check is not done.
