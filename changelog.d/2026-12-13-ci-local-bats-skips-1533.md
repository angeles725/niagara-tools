### Added — ci-local --changed checks the skip reasons of changed bats files against the allowlist (#1533)

- `ci-steps bats-skips` (gate "check-bats-skips") scans `skip "..."` and `skip '...'` of changed `tests/*.bats`.
- Reasons the change adds are matched, with the matcher of `check-bats-skips`, against `tests/bats-skip-allowlist.txt`.
- A change to the allowlist rechecks the tree and fails on a skip the old list allowed and the new one does not.
- A reason built from a variable is printed as `unchecked skip:`, not a failure; an untouched unlisted skip stays quiet.
