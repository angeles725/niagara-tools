### Fixed — shellcheck notes on the bats files of the test-waits change (#1550)

- `land.bats` (SC2016) and `prebuild-helper.bats` (SC2030/SC2031) carry the same `shellcheck disable` comments the other
  bats files use for a body that runs elsewhere and a variable that only a test's own subshells read.
