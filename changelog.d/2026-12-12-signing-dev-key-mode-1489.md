### Fixed

- `build-verify.md` § Signing per deploy target no longer says a supervisor accepts the per-machine development certificate. Whether a dev-signed jar loads depends on the target host's `niagara.moduleVerificationMode`: read it, pass `--expected-signer` for any station that is not a lab, and never import the development certificate into a production trust store; the 2026-09-01 live check stays as a dated observation. `BUILD-LOOP.md` § 6 no longer says "Sign (auto)" without the mode (issue #1489).
