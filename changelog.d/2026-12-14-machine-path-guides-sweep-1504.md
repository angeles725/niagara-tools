### Added — the machine-path sweep covers all of docs/ and the root guides (#1504)

- `tests/lint-machine-default-path.bats` MDP10 runs `lint-machine-default-path --strict` over `docs/` and over a
  copy of `CLAUDE.md`, `README.md` and `CONTRIBUTING.md`; MDP10b plants a real account in a copy of the guide.
- The client and machine names left `CLAUDE.md` and `docs/` earlier; `tests/client-names.bats` (CN1) pins them.
