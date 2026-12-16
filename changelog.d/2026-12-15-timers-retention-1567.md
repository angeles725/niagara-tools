### Changed — lint-timers retains derived Java views for one file at a time (#1567 F4)

- `lint-timers` now runs its checks per file and collects rows by pass, preserving report order and partial output
  on a permissions read error. It reuses existing Java views without adding new caches to files held by other rules.
- Median peak RSS fell from 26 to 20 MiB on 200 synthetic Java files and from 102 to 38 MiB on 1,600 files
  (100 simple methods per file, five runs of `n4lint lint-timers` per build with `GOMAXPROCS=2`, Linux amd64).
