### Changed — one resolver for the expected-signer precedence

- `buildstatefields.ResolveSigner` owns what `build-module` and `ng-deploy` did twice (#1568 rO item 5, rR item 1):
  a malformed record of the module is an error first, the signer of the `--target` block replaces the record of the
  file, and the record is then compared with the configured `niagaraSigningAlias` (match, adopt it, or mismatch).
  Both tools now call it and keep only their own messages, exit codes and gradle hand-off.
- No change to any message, exit code or option; a table test in `buildstatefields` pins every precedence case.
- `modjar.ExpectedSigner` (configured alias, else the deployed jars' signer) is the next tier, not a copy of that
  precedence, and is left as it is.
