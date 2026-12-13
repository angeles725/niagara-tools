### Added — client pre-push blocks a signing root with no niagaraSigning block; doctrine and triage row (#1481)

- A module that records an `expected_signer` (not `unknown`) in BUILD-STATE.md is checked at push: an L15 row blocks.
- A toolbelt without `lint-structure.sh` skips the check and says so; a module with no recorded signer is unchanged.
- `skill/SKILL.md` step 4: never hand off jars of a direct `gradlew` call; run `verify-module.sh --expected-signer`.
- `types/diagnostics.md` triage row: `Could not validate cert chain` is a signer mismatch first, never a cert import.
- Not done: L15 as FAIL in `lint-structure.sh`, and the one-shot audit that lists roots without the block.
