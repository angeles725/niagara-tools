### Changed — third-party roots outside vendor/ get the ES-floor and known-defects checks (#1354)

- New package `go/internal/thirdparty`: the one definition of a third-party root below `src/rc`: a directory with a
  `LICENSE`/`LICENCE`/`COPYING`/`NOTICE` file (as `report-module` already read it), or one named by a
  `vendored-root: <path>` line of `rc/vendor/THIRD-PARTY.md`. A path with a glob character, or under `vendor/`, `ext/`
  or a dot entry, is not a root.
- `lint-vendor-floor` parses the `*.js`, `*.mjs` and `*.cjs` files of every root at the ES floor, with `rc/vendor`.
  An rc dir with a root and no `vendor/` is no longer "nothing to check"; with no `*.js` the note adds "or its
  third-party roots". Rows name the file by its path below rc.
- `lint-vendored` judges the files of a root against `rc/vendor/VENDORED.md`, listed by their path below rc, and the
  known-defects table. A missing ledger adds one sentence about it.
- `report-module` runs both lints when the rc dir has a root; the `vendored code outside vendor/` row now says the floor
  and the defects checks read the root where it is. ESLint ignores the declared roots too.
- Not done: a `vendored_roots:` list in the BUILD-STATE envelope. The ES-floor tests that parse with acorn skip here
  (acorn is not installed); the roots are pinned with a stub node and the tool-missing exit 4.
