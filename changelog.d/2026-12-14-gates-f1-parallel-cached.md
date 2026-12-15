### Changed — ci-local --changed: the tree gates run in parallel, each with its own output, and pure-Go ones use the test cache (#1567 F1)

- The gates start before the lint checks, at most `-j N` (default 3) at a time. Each has its own output file,
  `RUNNER_TEMP` and failure count under `$WORK/gates/`; the logs print in table order and the failed count is the same.
- `go test -count=1` stays only for the gate packages whose tests start a subprocess (`FreshPkgs` in
  `go/internal/cisteps/gatescmd.go`: buildstate, scaffoldmodule, vendorfloor, checkclientsource, cisteps, livewrite, prepush,
  skillinstall; measured with `strace -f -e trace=execve` over every gate package's test binary). The rest use the cache.
- `tests/ci-local-parallel.bats` pins the overlap (gates that wait for each other), `-j 1`, the order and the counts.
