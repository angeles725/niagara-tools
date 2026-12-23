### Added — module-type and Niagara-version matrices, and a CVE lookup (#1772)

- `build-n4-module-kit/matrices/module-types.md`: one row per module type with its scaffold, templates, guide cards,
  lints, tests, what proves it and its known gap. Live proof is claimed only with a repository record.
- `build-n4-module-kit/matrices/niagara-versions.md`: the 4.13, 4.14 and 4.15 differences that change what you write,
  and the CVEs affecting Niagara Framework from vendor bulletins and NVD, with the date each was checked.
- `kit-matrix` generates both tables from their `.json` files; `--check` fails on a stale table, a scaffold type
  without a row, a missing file or a template directory in no row. `kit-matrix cve <version>` prints the rows that
  apply to an exact version. No match is not proof of safety.
