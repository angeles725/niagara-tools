### Fixed

- The live cards no longer cite a line of a launcher script: `build-verify.md` points the `GARGS` claim at `go/internal/buildmodule/gradleconf.go` (`gradleArgs`), `BUILD-LOOP.md` points the station-lock recipe at `patterns.go` (`logCleanLocked`) and drops the `verify-module.sh:336` and the `split-package-check.sh:16` / `lint-timers.sh:49/:72/:77` line cites. A bats case (`tests/kit-build-loop-docs.bats`) fails on a `<script>.sh:<line>` cite into any `go_tool_bin` launcher in the two guides. The `STALE_LAUNCHER` finding of `kit-cite-resolve` is Go code and remains (issue #1500).
