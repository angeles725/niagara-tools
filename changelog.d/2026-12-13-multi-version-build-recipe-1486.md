### Added — build-verify.md: one build-and-deliver loop for a module on several Niagara versions (#1486)

- § Build target gets the recipe: one build-state file and one env file per install, a `build.sh` / `ng-deploy.sh` loop.
- `tests/build-sh.bats` BS-multi-target pins it: each file builds against its own home, the other home is exit 10.
- Not done: the `.build-targets` file and a target-aware `--target` (code in `go/internal/buildmodule` and `ngdeploy`).
