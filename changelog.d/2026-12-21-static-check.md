### Added — one static check and one page for the Go base

- CI runs `staticcheck`, pinned to 2026.2.2, for defects and dead code. Its 37 rows are corrected: unused functions,
  values assigned and never read, and one loop that ran once (#1796).
- `go/BASE.md` says which package owns each concept, what may import what and which files a new check touches. A test
  keeps those relations.
- Four defects made on purpose that no test saw now fail one. Copies and functions that only their own tests called are
  removed; the lint rows stay the same (#1796).
