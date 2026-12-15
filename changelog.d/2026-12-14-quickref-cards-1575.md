### Added — a generated one-page quick-reference card per module kind (#1575)

- `build-n4-module-kit/quickref/<kind>.md` for logic, dashboard, driver, library, service and wb (no scaffold yet).
- Each card: the BUILD-LOOP phases that apply, the commands, the FAIL lints (from the lint index), the files to touch.
- `go/cmd/quickref` generates them; `--check` fails when a committed card is stale, and `ci-local --changed` runs it.
- `build-n4-module-kit/README.md` links the cards from a "Quick reference" section.
