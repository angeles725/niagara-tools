### Fixed — tests/ci-pins.bats keeps one assertion per line, as the errexit lint wants (#1566 C3)

- The `&&` lists of assertions in PIN-shellcheck and PIN-javac let an early false assertion pass; each is its own line.
