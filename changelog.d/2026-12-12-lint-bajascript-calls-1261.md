### Added — lint-bajascript-calls

- New `toolbelt/lint-bajascript-calls.sh [--strict] <src-root>` (WARN, advisory; issue #1261) over a module's `.js` files that name
  `baja` (`*.min.js`, `build/`, `node_modules/`, `vendor/` and `dist/` are not read): WARNs a `.set(` with one argument that is not an
  object literal on a receiver BajaScript gave the file (`p.set(23.5)` leaves `slot` and `value` undefined, on every version: the
  error is "Cannot read properties of undefined (reading 'getName')", the call form, not the platform version), an object literal with
  a `slot` and a number or string literal `value` given to `set(` or `invoke(` ("Can only set BValue Types as Component Properties"),
  an `ok:` or `fail:` callback in the argument of a BajaScript call (deprecated: use the Promise), `baja.lex(` and `.getValueOf(`. The
  promise form, a baja value, a Map's `set` and a file that is not BajaScript are clean; `// bajascript-ok: <reason>` directly above a
  call waives it. Rule package `go/internal/lint/rules/bajascriptcalls`; `types/frontend-standard.md` § 6 gains the paragraph "BajaScript
  call forms" with the call form, the error text and the `[CERT-doc]` citation; `tests/lint-bajascript-calls.bats` BSC1-BSC5.
- `report-module` runs `lint-bajascript-calls` (WARN rows relayed, no verdict row) on every `-ux` artifact's `src/rc/`.
