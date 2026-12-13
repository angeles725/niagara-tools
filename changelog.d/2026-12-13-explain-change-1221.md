### Added — mcp-n4 new `n4_explain_change`: the likely mechanism behind a value change of a point (#1221)

- `n4_explain_change(point, at, window)` is read-only (no plan, no token, nothing journaled). One read joins the audit
  rows of the point (the read of `n4_read_audit`), the links into it (the link scan) and its active level, override and
  schedule (the reads of `n4_override_audit`); it has no query of its own.
- `verdict` is `override-expiry`, `user`, `schedule`, `link`, `driver` or `unknown`, always with the `support` items
  behind it. A failed audit read gives `unknown` with `audit_rows` `not_checked`, never `link` by elimination; a link
  into an input that is not the active level explains nothing.
- The reply says it is a lead, not a proof, and that links, schedule and override are read now, not at the time asked.
  The BACnet export descriptor is not looked up.
- Fake station only; refs #1221, not closed: the audit `target` form, the duration text of an `Invoked` override row and
  the `proxyExt` slot are not confirmed on 4.14.0.162. `override_audit_read.go` now shares `scheduleOf` with it; the
  reply of `n4_override_audit` is unchanged.
