### Changed — lint-structure L15 is a FAIL for a module that records its signer; audit script for client roots (#1481)

- `lint-structure` L15 (a root that applies `com.tridium.niagara-signing` with no `niagaraSigning {}` block) is a
  FAIL, exit 1, when the module's `BUILD-STATE.md` records an `expected_signer` other than `unknown`; without one it
  stays a WARN. A direct `gradlew` build of such a root would sign with the development key.
- New `scripts/audit-signing-roots.sh <client-dir>...`: the one-shot audit that lists the gradle roots that still
  lack the block (`NO-SIGNING-BLOCK <path> (expected_signer: <alias|not recorded>)`), one row per root; exit 1 when
  any, 3 when a directory holds no module. It reads source files only.
- Go: `buildstatefields.RecordsSigner`; `tests/lint-structure.bats` LS15-signer*, `tests/audit-signing-roots.bats`.
