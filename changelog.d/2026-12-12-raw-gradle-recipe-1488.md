### Changed

- `build-verify.md` § Raw gradle runs from `<gradle-root>` (the directory that holds `gradlew`; a worktree's root), says that `:jar` installs into `<niagara_home>/modules` (point `-Pniagara_home` at a mirror) and that a raw run is not gated (run `verify-module.sh --src <MOD dir> --expected-signer <alias> <jar>` first). `<module-root>` is defined once, and `BUILD-LOOP.md` names `<gradle-root>` beside the `build.sh` argument-order warning (issue #1488).
