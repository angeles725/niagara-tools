### Added — report-module: a third-party root outside vendor/ is not linted by ESLint, one WARN row names it (#1354)

- A directory below `src/rc` (not `vendor/` or `ext/`) holding a LICENSE, LICENCE, COPYING or NOTICE file is a root.
- ESLint ignores each root: no FAIL per upstream style rule. One WARN `eslint  vendored code outside vendor/: <root>`.
- `types/frontend-standard.md` says vendored code lives under a path segment named `vendor`.
- Not done: the ES-floor and known-defects checks still read only `rc/vendor/`; `THIRD-PARTY.md` entries and
  a BUILD-STATE `vendored_roots:` list are not read.
