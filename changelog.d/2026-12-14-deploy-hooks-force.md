### Fixed — `--force` of the hook installers keeps what it replaces (#1566 C7)

- `install-client-hooks --force` copies the different `.githooks/pre-push` it overwrites to `pre-push.bak` (`.bak.2`,
  `.bak.3` when one is there: never written over) and prints where; git never runs such a file.
- `--force` over another `core.hooksPath` of either installer records the old value as `n4kit.previous-hookspath` in the
  local git config and prints it; a second `--force` keeps the first record.
- `install-hooks --uninstall` sets the recorded value back and drops the record, instead of leaving none.
