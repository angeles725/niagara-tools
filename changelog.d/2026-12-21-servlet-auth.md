### Changed — the servlet `auth` check asks for a permission decision, not for a named user (#1798)

- **Handlers that passed before now fail (#1798).** `lint-servlet` `auth` is satisfied only by a permission decision
  that stops the request before the write. A handler whose sole gate is `op.getUser() == null`, or that only reads or
  logs the user, now gets `FAIL auth`: add `if (!target.getPermissions(op).hasOperatorWrite())` with a 403 before the
  write (`types/servlet-write.md`). The row reads "handler writes without checking the caller's permission on the
  target".
- `lint-servlet-write-guards` `no-target-permission` now needs a check that stops the request, so a permission read
  whose result does not guard the write gives a row. Both servlet rules share one list of write calls, which includes
  `setBoolean`, `setString`, `add` and `remove`.
- Both servlet rules read a few forms of a check and give a row for any other: see `types/servlet-write.md`.
