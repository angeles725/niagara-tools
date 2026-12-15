# kit-common changelog

Semantic versions (`KitCommon.VERSION`): MAJOR a changed or removed signature, MINOR an added core or method, PATCH a
fix with the same signatures. Each release has a section here and, when a consumer has to act, one in `UPGRADE.md`.

## 1.0.0

### Added
- `LoginScreen`: the login page's password-step choice from the station's schemes (the same first screen for every
  user name).
- `SafePaths`: the redirect target kept to the application's own pages and the asset path check (dot segments,
  backslash, percent escape, leading double slash).
- `CsvCell`: formula-safe CSV cells.
- `BoundedExecutor`: a named single-thread executor with a bounded queue and a start/stop lifecycle.
