### Added — template-drift: which kit fixes a module's copy of the login or export template lacks (#1572)

- New read-only `toolbelt/template-drift.sh <path>...` (`go/cmd/template-drift`, `go/internal/templatedrift`): per module
  root it prints the template the code came from (dashboard-login, service-job), the shape found (old or current),
  `kit-common=yes|no` and the fixes missing, named by what they do (the same first screen for every user name, no web
  session per anonymous hit, normalised asset paths, formula-safe export cells, streamed rows, a log line per N rows).
- The fingerprints are token runs (comments and white space dropped, literals folded) embedded as data, taken from the
  history of the templates; a run never reads version control. `--summary` prints only the counts line, naming no path.
- Exit 0 current, 1 an old shape, 2 usage, 3 no module root. Fixtures: `tests/fixtures/template-drift` (old, current,
  shared). Routed in BUILD-LOOP.md and skill/SKILL.md.
