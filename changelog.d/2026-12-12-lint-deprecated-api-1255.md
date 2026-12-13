### Added — lint-deprecated-api, gen-deprecated-api

- New `toolbelt/lint-deprecated-api.sh [--strict] --version <version> [--next <version>] [--data <dir>] <src-root>` (issue #1255): FAILs an
  import of an API type that the build's target version deprecates, and a call, field or constructor whose receiver resolves to the class
  of a deprecated member with the same arity (a static call through an imported class, an instance call on a name declared with it, an
  unqualified or `this.`/`super.` call in a class that extends one, a constructor); with `--next <version>` the entries the next version adds
  are WARN rows. It prints the page's replacement text and, in its first row, the lists it used. A receiver it cannot resolve is not judged:
  a `toString()` or a `List`'s `add` gives no row; a method the class declares itself with that name and arity is its own. `--version` takes a
  registered version (`4.14.0.162`) or its major.minor (`4.14`), so `report-module --target-version 4.14` passes straight through (a SKIP row
  with no `--target-version` or no list for it). Rule package `go/internal/lint/rules/deprecatedapi`; `types/module-wiring.md` § 4.6 names the
  lint with its `[CERT-doc]` citation; `tests/lint-deprecated-api.bats` DA1-DA5.
- New `toolbelt/gen-deprecated-api.sh <version> <deprecated-list.html> [<out-dir>]` and `--all <niagara-help-dir>`: one script rebuilds
  `data/deprecated-api/<version>.tsv` (kind, member, replacement text) from the bajadoc copies; the lists of 4.13.2.18 (189 entries), 4.14.0.162
  (208) and 4.15.6.20 (1,224, the 1,222 of the issue and 2 enum constants) are committed. `tests/gen-deprecated-api.bats` GDA1-GDA4.
- `report-module` runs `lint-deprecated-api` (FAIL and WARN rows relayed) on every artifact's `src/` with its `--target-version`.
