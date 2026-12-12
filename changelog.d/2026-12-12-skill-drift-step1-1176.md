### Changed — skills: step 1 names the skill-drift check (#1176)

- `mcp-n4-kit/skill/SKILL.md` (step 1, after the version floor) and `build-n4-module-kit/skill/SKILL.md` (step 1, the orient guard) now name `scripts/check-skill-drift.sh --skill <skill> --all` and the fix `scripts/install-skill.sh --skill <skill> --harness all --force`, so a session can verify its own launcher is current.
- The hook half was already on main (`.githooks/post-merge`, `.githooks/skill-drift-warn`; `tests/skill-drift-hook.bats` SDH1-SDH8: a pull that changes a skill prints the drift and the fix, a current install prints nothing). New test SDH9 pins the step 1 text of both skills.
