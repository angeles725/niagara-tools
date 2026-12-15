### Added — `n4kit`, one entry command over the kit's tools, and one exit-code table (#1579)

- `toolbelt/n4kit.sh <verb>` (`go/cmd/n4kit`, `go/internal/n4kit`): `new`, `build`, `deploy`, `lint`, `state` run
  `scaffold-module.sh`, `build.sh`, `ng-deploy.sh`, `report-module.sh` and `kit-state.sh` with the arguments unchanged
  and the tool's exit code kept; `doctor` runs a doctor command once #1552 adds one, and `verify` (#1573) and a
  `doctor` with none exit 69 "not yet available". No tool's exit codes are renumbered.
- `n4kit exit-codes` prints the one table (`go/internal/n4kit/exitcodes.go`) that maps every tool's code to a shared
  meaning; `--shared-exit` returns the shared code. `EXIT-CODES.md` is generated from it (`exit-codes --markdown`);
  `N4KIT_CHECK=1` makes `go test ./internal/n4kit` and `tests/n4kit.bats` fail when it is stale.
- `n4kit help [verb]`, `n4kit completion bash`, `tests/n4kit.bats` (9 tests through the launcher) and a README section.
