### Changed — one bash CLI lib (`scripts/lib/cli.sh`) for `die`, usage and the exit-code names

- `scripts/lib/cli.sh` names the shared exit classes of `EXIT-CODES.md` (`EXIT_USAGE` 2, `EXIT_PREREQ` 3, and the rest) and gives `die <code> <message>`, `usage_exit` and `cli_name`; `tests/cli-lib.bats` pins each constant to that table.
- 14 scripts (the 10 Go launchers of `scripts/` that carried the same "no Go module" stanza, `land.sh`, `bats-shard.sh`, `gen-shard-weights.sh`, `audit-signing-roots.sh`) use it instead of their own `printf … >&2; exit N`. Every exit code and stderr line is unchanged; scripts whose codes differ from the convention (`issue-area.sh`, `pr-size.sh`, `pr-size-base.sh`) are not migrated until that is decided as a contract change (#1551).
