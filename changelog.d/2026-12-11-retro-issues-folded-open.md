### Changed — the still-open rows of a folded retro are filed and checked (CONTRIBUTING.md § 6.3)

- `retro-issues.sh` reads a retro's `review-status`. On a `folded` retro it files only the rows whose delta starts with `OPEN`, `DEFERRED` or `PARTLY APPLIED` (bold allowed) and have no trailing `#N`; every other row is history, counted as `N skipped (history)` and never filed. Pending retros and retros without a status behave as before, and a folded retro named on the command line follows the same rule.
- `retro-issues.sh --check-unlinked all` now checks those open rows of every folded retro too, so CI fails when a fold leaves an open row without an issue.
- `mcp-n4-kit/retros` is scanned next to `build-n4-module-kit/retros`; its retros are in-kit (no alias needed) and default to the `mcp-n4` area.
- An issue title no longer starts with the status lead (`OPEN (…).`, `DEFERRED 2026-11-23 (…)`, `PARTLY APPLIED 2026-11-15.`): `retrorows.WithoutOpenLead` drops it, so the title starts with the change.
- The six open rows left in folded retros are filed (#1414–#1419) and their rows carry the issue number.
