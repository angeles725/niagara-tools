### Fixed — NEXT context excerpts and lab tools
- `n4kit --context-json`: a heading excerpt now runs to the next heading of the same or a higher level. It used to stop
  at a deeper heading or at a `#` line in a code fence and still report the excerpt as complete.
- `lab_retention.py`: options that do not go together exit 2 with a usage message, not 3 (blocked).
- `metrics.py` and `attribution.py` print costs with every digit; they used to round them through a float.
- `pure_timing.py` and `workloads.py` report the ratio of each round, which shows a slowdown the 0.25 s margin hides.
- The NEXT runners accept any branch that contains the first NEXT commit, except `main`; they used to check the name.
