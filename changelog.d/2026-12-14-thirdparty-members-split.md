### Changed — report-module members split by scope

- `members.go` keeps the per-artifact steps; the once-per-module steps and `Scripts()` move to `members_module.go`, so the list stays under the 200-line limit as members are added.
