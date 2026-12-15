### Changed — stale "RED today … does not exist" bats headers restated, and a check rejects them

- 24 `tests/*.bats` headers said "RED today: <tool>.sh does not exist" for tools that have landed; they now say they are red-first history (#1553).
- `tests/kit-links-stale-red.bats` rejects a comment that says RED and names an absent `*.sh` that exists under `toolbelt/`, `scripts/` or the repo root.
