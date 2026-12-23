### Added — One entry for any agent, and issues that can be finished without asking
- `AGENTS.md` routes any agent by branch and by task, with the working order, the checks and what needs a person.
- The issue forms ask for reproduction steps, acceptance criteria, affected files and what finishing needs. A pull
  request template asks for the proof of each claim.

### Fixed — Tickets opened by the kit
- `kit-ticket.sh` opens issues with `area:build-n4-module`. Its three old labels do not exist in the repository, and an
  issue without an area label fails the "Issue area" workflow.
- `CLAUDE.md` and `CONTRIBUTING.md` name the same gate, `scripts/ci-local.sh`.
