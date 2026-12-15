### Added — lint-type-spec: a module:Type that is not in the type registry of the target version (#1557)

- New `toolbelt/lint-type-spec.sh [--strict] --version <v> [--index-dir <dir>] <root>` reads the index of
  `type-index.sh` and checks every `module:Type` in `*.java`, `*.js`, `*.bog`, `*.px`, `*.palette` and
  `module-include.xml`. A spec in a type context (`Sys.getType`, `@AgentOn`, a BQL `from` clause, a `t=` attribute,
  `baja.$`) whose module is in the registry and whose type is not is a FAIL with the nearest type names ("did you mean
  alpha:Point?"); a module the registry lacks is a WARN; the same text in any other string is a WARN only when its module
  is in the registry (`"Mode:Auto"` is no type). A module's own types come from its `module-include.xml`.
  `// type-spec-ok: <reason>` above a Java or script line waives it.
- With no index the lint exits 4 with `type index not available, run type-index`, never 0: the n4lint engine gives a
  `Configure` error its own exit code (`lint.ExitError`). `report-module` runs the lint with `--target-version` and
  prints a SKIP row for that exit, or for an artifact with nothing to read.
- `types/module-wiring.md` § 4.7 names the lint and cites the devguide for the `module:Type` forms. Rule package
  `rules/typespec` (with `rules/indexed`, shared with the next lint); `tests/lint-type-spec.bats` TS1-TS4.
- Sweep (4.15.6.20): the 4 kit fixtures and the 3 lintable templates are clean; the 77 scannable test fixtures give 27
  WARN (placeholder client modules in bog fixtures), 0 FAIL.
- Not done: a dependency floor check (the index holds each module's dependencies); a `.px` element named by its type.
