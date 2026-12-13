### Added — a check that no live surface or fixture names a client or a machine path (#1508)

- `tests/client-names.bats` reads every tracked file against `tests/client-names.txt` (a minimum list of client project names, the home path and the client folder; the client-guard hook holds the full one) and fails with the file, line and text, whatever the guard exempts.
- Kept as history and left out: `retros/`, `ledger.d/`, `openspec/changes/archive/`, `CHANGELOG.md`, `changelog.d/`; the id of a retro, memory or `retros/` file is cut from a line before it is judged. A few paths that code reads (the orient-guard folder, the citation resolver's client root, the blessed client read tree) are `allow` lines with their reason.
- The live cards, guides, toolbelt headers, templates, the config example and the fixtures (bog-audit, lint, triage-console, commissioning-verify goldens) now use neutral names.
