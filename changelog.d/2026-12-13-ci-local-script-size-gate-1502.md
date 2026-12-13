### Changed — ci-local.sh --changed runs the file-size gate for a changed shell or JavaScript tool (#1502)

- A changed `*.sh` or `*.js` under `build-n4-module-kit/toolbelt` or `scripts` now runs `go test ./internal/filesize`.
- Before, only a Go change did: a shell tool over 200 lines without a `script-debt.txt` line was left to CI.
- Pinned by `go/internal/cisteps` tests and the `tests/ci-local-filesize.bats` case CLF9.
