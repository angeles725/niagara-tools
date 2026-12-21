### Added — an agent evaluation that needs no model (`n4-platform/agent-eval`, issue 1773)

- `score.py ANSWERS` scores any agent's answers, handed in as plain files, on twelve cases: one line per check, a total
  per case and an exit code. It never executes anything from an answer.
- Each expected fact cites a kit file and line; the self-test fails when that line no longer says it.
- Every case ships a good answer and bad answers that must each fail on a named check.
- After a first trial: a worked audited operator action (`types/actions.md`), how to list writable points
  (`types/queries.md`), the package of `CsrfException`, and the station checklist linked from `AGENTS.md`.
