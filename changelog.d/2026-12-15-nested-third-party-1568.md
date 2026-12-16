### Fixed

- Avoid duplicate checks and warnings for nested third-party roots when a sibling sorts between them,
  such as `lib`, `lib-addon` and `lib/js`. This also applies to existing licence and ledger roots (#1568).
