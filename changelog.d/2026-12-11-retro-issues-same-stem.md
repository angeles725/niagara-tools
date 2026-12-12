### Fixed — `retro-issues` takes two kit retros that share a file stem

- A run that names a retro of `build-n4-module-kit/retros` and one of `mcp-n4-kit/retros` with the same stem no longer exits 3 with `share the name`. When (and only when) two kit retros of the run share a stem, each is named `<kit>/<stem>` (`build-n4-module-kit/x`, `mcp-n4-kit/x`) in its issue marker, its `**Source:**` line and its titles, so the two never collide and a rerun finds the same issues.
- A stem that is unique in the run keeps the bare name, so every marker filed before still matches and no existing issue is filed again. An issue filed under the bare stem before the stem was shared is taken by the qualified retro whose row text it holds (and only that one); the other retro's row is planned as new and still goes through the dedup search.
- `--only` / `--new` accept `<kit>/<stem>:<id>` for a qualified retro; `<stem>:<id>` names that row in both.
- Two retros outside the kit that share an alias, and an alias that spells a kit stem, still fail with `share the name`.
