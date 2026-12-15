### Fixed — prebuild helper no longer builds a tool twice under bats -j

- `tests/helpers/prebuild.bash` (`go_tool_bin_once`): a caller that had looked for the build record just before the first builder finished could take the freed lock and build the same tool a second time (flaky `PB2` in CI, issue #1550). The caller that takes the lock now looks for the record again, a waiter whose builder failed starts over through the lock instead of building unlocked, and only the lock's owner removes it. New test `PB2b` pins the gap with a caller held between its check and the lock.
