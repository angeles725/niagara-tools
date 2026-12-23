### Changed — tests for unguarded lines, and faster black-box tests (#1802, #1804)

- `build.sh`: a jar that fails a gate is also removed from `modules/` when what was there before the build was not a
  file (for example a directory). It was left there.
- Tests now fail if a verify gate ending in 2 or 127 is accepted, if a home jar outside the mode gives the expected
  signer, if the build goes on without the backup of the deployed jar, or if a failed restore leaves its temporary
  file behind.
- The `cardwidth` check no longer fails when a card has fewer long lines than its baseline; `go test -v` prints the
  lower number and the command that records it.
- The `mcpn4` black-box tests run in parallel, except those that need a short real window, run a binary they wrote,
  or close the server's output.
