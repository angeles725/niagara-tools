### Fixed — no command ends clean over an argument it ignored or a source it could not read (#1789, #1791)

- Every lint with `--strict` takes it in any position before `--`. An argument that would have been dropped, such as a
  second folder in a lint that checks one, is refused with the command's usage exit. A path really named `--strict` is
  given as `./--strict`.
- `commissioning-verify` exits 3 and ends `INCOMPLETE` when a source that exists cannot be read, also a `--bog` that is
  malformed or empty. `template-drift` exits 4 (an old shape still exits 1) and `signing-inventory` exits 2, each naming
  the path and the cause.
- `lint-type-spec` and `lint-spa-poll-rate` exit 3 when a lexicon, `module-include.xml` or `rc/` file they read
  outside the scanned folder cannot be read.
