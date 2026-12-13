### Changed — lint-null-context-write: writes that carry no Context at all

- `toolbelt/lint-null-context-write.sh` gains three WARN rows (issue #1263), `no-Context write in <place>: <source>`: `add(` with two
  or three arguments, `remove(` with one and a generated one-argument setter `setX(v)`, on a component other than `this`, inside a
  `do<Action>` with no Context parameter, a request handler or a thread body (`run()`, or a lambda or anonymous class given to
  `new Thread(`, an executor or a worker); and, in a thread body only, `set`, `setInt`, ... and `invoke` with no Context argument.
  With no user in the Context the platform runs neither the permission check nor the audit record. A component seeding itself
  (`this`, an own child, no value from a parameter, a file that serves no request), a call that passes a Context, a receiver
  declared as a collection, a servlet response or an atomic, and a line that already has a null-Context row are no row;
  `// null-context-ok: <reason>` directly above a call waives these rows. Existing rows and their fixtures are unchanged.
- The lint now takes an optional leading `--strict` (exit 1 on any WARN row; usage `lint-null-context-write.sh [--strict] <src-root>`);
  without it the exit status is as before (0 on rows, 3 on usage or environment errors).
- `types/security.md` § 1.1 names the new rows with their `[CERT-doc]` citation; `tests/lint-null-context-write.bats` NCW-nc1 to NCW-nc4;
  shared `linescan.ArgRanges` (also used by the `Clock.schedule*` reader). `report-module` already runs the lint.
