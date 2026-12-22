### Fixed — tools that dropped input or acted on everything without saying so

- `retro-issues.sh`: an `--only` or `--new` that names no row id is a usage error; an empty `--only` selected every row.
- The CI replay of `ci-local.sh` refuses a line inside `steps:` that it does not read, and names it, instead of
  dropping, joining or cutting a step.
- `lint-bats-errexit` reports a `!` or an `&&` list of assertions that ends a loop body, also in the test's last loop.
- `ledger-check.sh` checks the rows under a `###` subsection of `## Versions`, and reads `\|` as text of its cell.
- `slot-coverage.sh` ignores blanks around a lexicon key, so it finds the duplicate and no longer calls an indented
  lexicon empty.
- The agent evaluation accepts `sed` only as a `-n` line print, and `grep` and `rg` only with plain search options
  (#1807).
