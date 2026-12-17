### Changed — Reduce memory use in hot write checks
- `lint-changed-hot-write` and `lint-persist-hot-write` collect accumulator names from every Java file but retain only property candidates for the final checks in each root (#1567).
