### Fixed

- `corpus-index.md`: the 33 rows whose "Where" column named a generated, gitignored file (`toolbelt/INDEX.md`, `BUILD-STATE.md`) now name the stable source: the guide section, the card under `types/`, or the lint script that carries the block's contract (`toolbelt/lint-<name>.sh`), so a fresh clone resolves every pointer and `kit-cite-resolve --strict` fails when a named lint script is deleted. `tests/kit-build-loop-docs.bats` pins both (issue #1505).
