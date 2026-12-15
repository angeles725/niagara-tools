### Changed — lint-nonexistent-api reads its API rows from data

- `lint-nonexistent-api` reads token rows from `rules/common.tsv`, plus `rules/<version>.tsv` when `N4LINT_TARGET_VERSION` matches. A new wrong API is one row plus one golden case. Malformed rows, or rows with no evidence, fail the tests with the file and line.
- New rows: the removed `BICollection` and `BIList`. Existing output is unchanged.
