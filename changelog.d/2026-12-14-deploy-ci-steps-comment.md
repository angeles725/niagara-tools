### Fixed — ci-steps drops the YAML comment after a `uses:` ref; the installer header names what `--force` keeps (#1566 C9, C7)

- `ci-steps` read `uses: actions/checkout@<sha> # v5.1.0` as a ref with the comment in it. It now takes the ref alone,
  so the SHA pins of ci.yml (C9) name their action as before. Only `uses:` values change; `go/internal/cisteps` has a test.
- `scripts/install-client-hooks.sh` header: `--force` keeps the overwritten pre-push as `pre-push.bak[.N]` and records the
  replaced `core.hooksPath` as `n4kit.previous-hookspath` (C7).
