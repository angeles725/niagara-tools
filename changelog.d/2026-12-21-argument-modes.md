### Changed — `n4lint`: every rule reads its command line the same way

- One parser replaces the ten argument modes. Options count in any position before `--`, which ends them;
  `-h` and `--help` print the usage line and exit 0. An unknown option (also `--strict` on a rule that does not
  take it), a second folder or an option without its value is named and followed by the usage line, with the
  rule's usage exit; no folder prints the usage line alone (#1806).
- Calls that were refused and now run: `-- <dir>` on every rule, and an option given after the folder
  (`--max-class`, `--max-method`, `--max-or`, `--min-interval-ms`, `--rule` of `lint-structure`).
- `lint-write-path` no longer skips an empty argument: `"" <dir>` is now refused.
