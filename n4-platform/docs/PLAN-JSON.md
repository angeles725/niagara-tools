# P5 — opt-in structured build plan

`n4kit --plan-json build <root> <module> [profile ...]` prints the profile plan of `build.sh` as one
`n4.result/v1` object (the proposal in `niagara-research/docs/n4-ecosystem/CLI-SPEC.md`). It is a read-only,
offline diagnostic: the answer comes from `buildmodule.PlanProfiles`, the same
owner `build.sh` uses (see [PROFILE-PLAN.md](PROFILE-PLAN.md)), and no tool, gradle, station or deploy runs.
Code: [go/internal/n4kit/plan.go](../../go/internal/n4kit/plan.go).

## Compatibility

- Recognised only as the **first** argument. `n4kit --shared-exit --plan-json` is still an unknown verb (2) and
  `n4kit deploy --plan-json` still passes the flag to the tool unchanged.
- Default `n4kit help`, `completion bash`, `exit-codes` and `exit-codes --markdown` are byte-identical: the flag is
  documented only by `n4kit --plan-json --help` (below) and this page. `EXIT-CODES.md` is unchanged.
- Raw and `--shared-exit` dispatch are unchanged. Tests pin `build` 53 (incomplete, 4) against `deploy` 53
  (refused, 5), `deploy` 40 against 41 (both 7, distinct raw codes and rows), and a child killed by SIGTERM
  (observed: stderr names the signal, 3, shared 1) against a child that exits 143 normally (passed through, no
  signal reported; shared 1 for `build`, 130 for `deploy`).

## Help (`n4kit --plan-json --help`)

```text
usage: n4kit --plan-json build <root> <module> [profile ...]

Prints the profile plan of build.sh for <root>/<module> as one n4.result/v1 JSON object on stdout,
diagnostics on stderr. Read-only and offline: it never runs a tool, gradle or a deploy, reads no
environment variable and reads only the module tree below <root>. Profiles: rt, ux, wb, doc (at most
8; none auto-detects). The output never echoes a path or an argument.

Exits (shared classes):
  0  planned          the plan selects at least one profile
  2  usage, rejected  wrong arguments; an invalid module or profile name, <root> not a directory,
                      a part that cannot be read, or a symbolic link where the plan would read the
                      module, a part, src or a gradle file (build.gradle or any visible *.gradle.kts,
                      dangling included)
  3  no_profile, missing_profile   build.sh would stop before gradle (its exit 10)

Fields: schema, producer, revision (null when unknown), operation, mode "plan", status, rawExit
(null: no tool ran), sharedExit, complete (false while anything is unknown), truncated, target
(null: never given), profiles, unknowns, omissions (checks a build runs and the plan does not),
effects {station, local, planned, plannedTotal, applied}, findings [{id, profile}].
```

## Result rules

- `status` is one of `planned`, `no_profile`, `missing_profile`, `rejected`, `usage`; `sharedExit` is the process
  exit. `rawExit` is always `null`: no tool ran, so nothing is inferred about one.
- `effects.planned` lists the gradle tasks as `<profile>:<task>` (no module name); `effects.applied` is always
  empty and `station`/`local` are `none`. More than 16 planned tasks are cut with `truncated: true` and the full
  count in `plannedTotal`.
- `complete` is true only with no unknowns. `target` is never an input of this shape, so `unknowns` always has
  `target` and the plan is never a build verdict. `revision` comes from the binary's VCS stamp; a modified or
  unstamped build reports `null` and `revision` in `unknowns`.
- Inputs are bounded (module `^[A-Za-z][A-Za-z0-9_]{0,63}$`, profiles from rt/ux/wb/doc, at most 8, root at most
  4096 bytes). A symbolic link at the module, a part, its `src` or any gradle entry `buildmodule.hasGradleFile` accepts
  (`build.gradle`, `build.gradle.kts` or any visible `*.gradle.kts` such as `Foo-rt.gradle.kts`, dangling
  included) is `rejected` for every considered part, requested or auto-detected: the plan reads nothing outside
  `<root>`. A regular custom `*.gradle.kts` still plans, and a hidden `*.gradle.kts` link or a part entry of
  another name (other than `src`) is unchanged: the gradle rule never reads it. `build.sh` itself accepts other
  profile names; the plan does not (an omission, not a change to `build.sh`).

## Evidence

`go/internal/n4kit/plan_test.go` (fixtures in `t.TempDir()`, stub tools that leave a marker if they ever run, an
environment reader that fails the test if called) and `TestSameRawCodeStaysDistinctPerVerb`,
`TestChildSignalIsObservedApartFromExit143` in `n4kit_test.go`.

The P2 dispatch replay includes this page. With `N4KIT_CHECK=1`, `TestPlanJSONDocCarriesTheHelp` requires the
exact help text here and no copy of this page in `go/`. `TestCommittedTableIsCurrent` checks `EXIT-CODES.md`
under the same flag.
