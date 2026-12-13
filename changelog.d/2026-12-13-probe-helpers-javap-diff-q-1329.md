### Added — toolbelt: javap-diff.sh and q.sh, fail-fast probe helpers for a two-install class comparison (#1329)

- `javap-diff.sh` compares a class or members between two install roots: IDENTICAL, DIFFERENT, MISSING-* (exit 0, 1, 2).
- A missing jar, a failed `javap`, output under 10 lines or a regex matching nothing is exit 3 and no verdict.
- A jar `unzip` cannot list is exit 3 even when Java 8 `javap` skips it and says "class not found".
- `q.sh` records one query under `pipefail` with its real exit code and nothing truncated; `-C DIR` sets its directory.
- `tests/probe-helpers.bats` runs each failure mode on the naive loop (fooled) and on the helper (not fooled).
- `types/diagnostics.md` § 7 says what IDENTICAL proves and not to trust one without these controls.
