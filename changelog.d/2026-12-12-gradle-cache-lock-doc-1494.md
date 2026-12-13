### Added

- `docs/knowledge-base/wsl-build-gotchas.md` Card 5, a row in `docs/GOTCHAS.md` and a bullet in `build-verify.md` name the gradle cache lock or damaged checksum file a killed build leaves (`Timeout waiting to lock …`, `Could not read … checksums`) and its recovery: `./gradlew --stop`, then delete only the single file the message names under `$GRADLE_USER_HOME/caches/`, never the cache (issue #1494). The classified exit text and the longer SIGTERM wait are Go code in `go/internal/buildmodule` and remain.
