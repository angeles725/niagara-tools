### Changed — lint engine: a sidecar file is read from disk once per run (#1567 F4)

- `lint.ReadSidecar(path)` (go/internal/lint/engine_sidecar.go): a path-keyed cache that lives for one `lint.Run`,
  results and errors alike; outside a run it reads every time.
- lint-structure's L10-L16 read gradle.properties (4 reads before, 1 now), settings/build scripts and BUILD-STATE.md
  through it. The rows are byte-identical: every lint golden and the reportmodule goldens pass unchanged.
