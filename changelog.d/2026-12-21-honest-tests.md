### Fixed — tests that could pass with a broken tool, and two slow test files (#1803, #1804)

- Fifteen tests now require the exit code, and where it matters the text, of the tool they run; each fails when the
  tool is replaced by a script that ends with 70 (#1803).
- A comment pin in `tests/lint-recovery-path.bats` is now a behaviour test, and one in `tests/bog-audit.bats` is gone:
  BA11 and BA15 already cover it (#1803).
- Removed `tests/c8-close.bats` to `tests/c11-close.bats`, which only ran behind a campaign switch, and
  `go/cmd/template-drift/main_test.go`, which asserted nothing (#1803).
- `tests/lint-doc-citations.bats` builds the lint index once per file, and `tests/ci-local-skips.bats` no longer runs
  the real shell-hygiene suite inside itself (#1804).
