### Changed — Go tools share one fsutil package and slices.Contains (#1551)

- New `go/internal/fsutil` (`IsDir`, `IsFile`, `Exists`, `CopyFile`, with tests) replaces the identical `isDir`, `isFile`/`isRegular`, `fileExists`/`exists` and exclusive `copyFile` copies; helpers that answer differently (symlinks not followed, an error to report, mode and times kept, a directory not counted) stay with their package.
- The string-slice `contains` helpers (and their `nameIn`, `containsName`, `hasFlag`, `known`, `mstpOmitted` twins) are gone in favour of `slices.Contains`; no tool output or exit code changes.
