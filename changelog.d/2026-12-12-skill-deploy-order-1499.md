### Fixed

- `skill/SKILL.md` gives the ng-deploy order as build → prechecks → type-count verify → gate → backup → copy, as `go/internal/ngdeploy` runs it (issue #1499). `README.md` and `CONTRIBUTING.md` still say "backup → build → copy → verify" and remain.
