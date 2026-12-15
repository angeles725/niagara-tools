### Added — lab experiments: the RuntimeLab test module and the `runtime-lab` runner (#1577)

- `labs/RuntimeLab`: four lab components (thread probe, slow `changed()`, ASYNC coalescing, monitor hold).
- `go/cmd/runtime-lab`: drives the experiments through mcp-n4; one JSON report per experiment, mapped to its gap.
- Dry run by default; a run needs `--station`, `--url` and `--i-understand-this-writes` on a lab station.
- Fan-out cost and `-doc` web help are an operator checklist; `labs/README.md` has the commands and `[CERT-live]` steps.
