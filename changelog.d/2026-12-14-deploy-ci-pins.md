### Fixed — ci.yml pins its shellcheck tarball and its actions, and the run-pure-test step fails on a failing bats (#1566 C3, C8, C9, G1)

- The shellcheck install downloads the tarball `scripts/lib/ci-local-tools.sh` pins and checks its sha256 before it is
  extracted (it was `curl | tar` with no hash); a mismatch is a hard stop.
- The run-pure-test.bats step sets `pipefail` and writes its TAP to a `mktemp` file under `RUNNER_TEMP`, not `/tmp`.
- Every `uses:` of ci.yml is a commit SHA with its release tag in a comment, as issue-area.yml and pr-size.yml were.
- `tests/ci-pins.bats` pins all three (it fails, never skips, on a missing file).
