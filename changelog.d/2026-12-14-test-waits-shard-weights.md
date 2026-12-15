### Changed — bats shards balance by a generated, measured weight table (#1550)

- `tests/shard-weights.txt` replaces the table kept by hand in `scripts/bats-shard.sh`, which reads it by default
  (no table: round-robin and one NOTE on stderr).
- `scripts/gen-shard-weights.sh` regenerates it from one `bats --formatter junit` run at `-j 4` (or `--from-junit` /
  `--from-times`); `--check` is advisory: WARN lines for files with no row, rows for gone files, an old table or
  drift against fresh times, exit 0 unless `KIT_SHARD_WEIGHTS_STRICT=1`.
- The CI bats job runs `--check` after the shard partition check, so a stale table shows as a WARN, never a failure.
