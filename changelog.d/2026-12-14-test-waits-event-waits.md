### Changed — tests wait for the event, not a fixed sleep (#1550)

- `tests/helpers/wait.bash`: `wait_for <timeout> <cmd>` and `wait_for_file`: a bounded poll (`wait-helper.bats`).
- Go: `testutil.Eventually`, `Wait` and `WaitFile`; the fixed sleeps that waited for a condition use them.
- Flaky under load, now fixed: `buildmodule` descendants test (read a child still named `sh` before its exec) and
  `previewshot` hung-server test (its fake server wrote the PID late; the shell writes it first).
- bats: `land.bats` holds a slow step on a release file, `ng-deploy.bats` waits until the run has taken the SIGINT, the
  `live-write-check` fake curl holds its race lock until the loser is refused, and three files use `wait_for`.
- Sleeps that are the behaviour under test stay, with a comment (a signal must not end the run while the lock is held).
