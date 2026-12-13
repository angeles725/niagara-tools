### Added — lint-machine-default-path: a markdown pass (#1504)

- `lint-machine-default-path` now also reads `*.md` under each root: a home, macOS/WSL user or Windows user path that
  names a real account (`/home/<name>/`, `/mnt/c/Users/<name>/`, `C:\Users\<name>\`) is a WARN row, in prose and in a
  fenced command alike; the first path of a line is the row. Placeholders (`<user>`, `$USER`), neutral names,
  `/home/niagara/` and URLs are clean.
- Client names are not read by the lint: the denylist stays on the machine, with the client-identifier guard.
- `tests/lint-machine-default-path.bats` MDP8 pins the row; MDP9 runs the lint on `docs/knowledge-base`.
- Go: the rc JavaScript pass moved to `rules/machinedefaultpath/script.go`; the markdown pass is `markdown.go`.
