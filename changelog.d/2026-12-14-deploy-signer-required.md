### Changed — ng-deploy refuses a deploy with no signer to expect unless `--accept-any-signer` (#1566 C2)

- No configured alias, no recorded `expected_signer` and no jar that names one signer is exit 10 before the build:
  the gate used to accept any signature with a WARN, which trusted the first signer unrecorded.
- The message says how to record it (`expected_signer` in the `BUILD-STATE.md` envelope or the `.build-targets`
  block, or `niagaraSigningAlias`); `--accept-any-signer` confirms the deploy and keeps the WARN after the gate.
- The deploy only reads that record, so refusing fits it better than writing one. `--no-gate` and mode B are not asked.
- `ACCEPT_ANY_SIGNER=1` in an env file is refused like `NO_GATE=1`. `usage.txt` and the build-verify docs say so.
