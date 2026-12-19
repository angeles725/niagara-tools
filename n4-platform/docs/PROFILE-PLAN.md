# P3 — offline profile planning

`build.sh` decides which `<MOD>-<profile>` parts gradle builds through one owner: `PlanProfiles` in
`go/internal/buildmodule/profile_plan.go`. The default chain's `selectProfiles` is its only caller and prints the
same rows as before. No CLI flag, message, exit code or effect changed. `--compile-only` keeps its own selection
of `.java` sources in `compileonly.go`.

## Contract

| Field | Meaning |
|---|---|
| `Request.Root`, `Request.Module` | Module root and `<MOD>`. A part is `<Root>/<Module>/<Module>-<profile>` |
| `Request.Home`, `Request.Target` | Target distribution (`niagara_home`, major.minor). Carried as given. Planning never reads them |
| `Request.Requested`, `Request.Explicit` | `--profiles` split as before. An empty `--profiles` auto-detects, the same as no `--profiles` |
| `Status` | `ProfilesPlanned`, `ProfilesNone` (exit 10, “no buildable profile”), `ProfilesMissing` (exit 10, first absent required part) |
| `Selected` | Parts to build, in build or request order. Set only when planned |
| `Required` | Parts named by `--profiles`. Each one must have a directory. A required scaffold is built (forced) |
| `Absent` | Parts without a directory. An auto-detected one is skipped silently. A required one fails the plan |
| `Scaffold` | Auto-detected parts missing a gradle file or sources. Each is reported with `==> skipping` and not built |
| `Unknowns` | `profile <name>` for a requested name outside rt/ux/wb/doc (still built if present). `target` when no target version is known |
| `Effects` | Gradle tasks planned for `Selected` (`clean`, `slotomatic` except doc, `jar`). Planning writes nothing |

Only the parts of the named module count. Another module, a part such as `Foo-se`, a part at the wrong level
or a lookalike name leaves an auto-detected plan unchanged. `--profiles $'\nrt'` names no part (first line
empty): exit 10, as before.

## Evidence

- `TestPlanProfiles` covers the typed outcome, including the check that planning leaves the tree byte-identical.
- `TestProfileSelection` and `TestRejectedProfilesLeaveTheTreeUnchanged` run the same cases through `Main`. A
  rejected selection prints one stderr row, runs no gradle, gate or report and leaves the module, home and
  temporary files unchanged.
- The lab differential (`.lab/engine-p3/differential.sh`, private) compares binaries built from `afff805ac` and
  from the working copy on 18 new inputs, including `--compile-only` and `--help`.
