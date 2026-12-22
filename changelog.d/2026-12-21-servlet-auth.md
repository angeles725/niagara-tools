### Changed — the servlet `auth` check asks for a permission decision, not for a named user (#1798)

- **Handlers that passed before now fail (#1798).** `lint-servlet` `auth` is satisfied only by a permission decision
  that stops the request before the write. A handler whose sole gate is `op.getUser() == null`, or that only reads or
  logs the user, now gets `FAIL auth`: add `if (!target.getPermissions(op).hasOperatorWrite())` with a 403 before the
  write (`types/servlet-write.md`). The row reads "handler writes without checking the caller's permission on the
  target".
- `lint-servlet-write-guards` `no-target-permission` now needs a check that stops the request, so a permission read
  whose result does not guard the write gives a row. Both servlet rules share one list of write calls, which includes
  `setBoolean`, `setString`, `add` and `remove`.
- **A check guards a write only when both name the same object (#1798).** A check of another object, of a parent or
  a child, or of a name that only looks alike, no longer passes. Every name in the object must keep one value: a
  reassigned local, parameter or field, a moved cursor or a name hidden by a lambda or loop variable gets no check.
  `user.getPermissionsFor`, `check`, `checkWrite` and `checkInvoke` count only on the caller's `getUser()`; a
  permission variable must show a write or invoke bit; a `null` or new `BasicContext` is no user. An invoke
  permission counts only for `invoke`.
- **More calls are writes.** `rename`, `setFlags`, `reorder` and a method reference such as `t::remove`.
- These now pass: a `user.check` inside a `try` whose every `catch` leaves, a `case` label, a bare block or
  `synchronized`; an `if` whose `else` leaves; an alias such as `BComponent c = target;`.
- Both servlet rules read a few forms of a check and give a row for any other: see `types/servlet-write.md`.
