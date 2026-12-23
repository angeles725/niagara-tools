# report-module golden cases

Each `*.txt` file is one run of `report-module` in the `golden.Runner` format
(`go/internal/lint/rules/golden/record/README.md`). `@DIR@` is the case tree (the run's cwd) and `@REPO@` the
repository root. `golden_test.go` replays every case with only the case's environment through a copy of the
toolbelt whose entries are symlinks to the real one; a case's `toolbelt/<member> (mode 755)` sections are stubs
that replace a member. A case that holds `toolbelt/.stub-rest` gets a stub that prints nothing and exits 0 for
every other `*.sh` member, so an orchestration case runs no real lint. The run must leave the tree as it was.

## Recorded cases (every name not starting with `truth-`)

Recorded from the bash tool as it stood before the port: `build-n4-module-kit/toolbelt/report-module.sh` at
commit `a98c3357` (`record.env` pins its sha256). The case families:

| Prefix | Covers |
|---|---|
| `cli-` | usage and pre-check exits (2, 3), `--` handling, every flag forwarded, empty flag values |
| `sum-` | summary pluralization, verdict and exit precedence (env 3 > FAIL 1 > INCOMPLETE 4), `--lint-only`, `--first-deploy`, uncounted statuses |
| `wm-` | the wiring-map sources (flag, `<root>/docs`, `<root>/../docs`), a path holding `&`, the map named in the detail |
| `rows-` | the shared row parser: `site`, `ws`, `base`, `nosite`, `swap` + keep, and the STALE/DRIFT as-WARN relay |
| `verdict-`, `lint-` | the lint verdicts (`-`, `rows`, `fail`), exit 3, a non-zero exit with no row |
| `par-`, `adv-` | the PASS wording after relayed WARN/ADVISORY rows, the advisory members' ERROR reason |
| `gate-` | the artifact-suffix (`-rt`, `-ux`, `-wb`, `-se`) and `src/`, `src/rc/` gates |
| `sc-`, `lt-`, `la-`, `ltf-`, `plano-`, `vm-`, `srv-`, `esl-`, `vf-`, `schema-`, `wp-`, `mm-`, `tc-` | one member family each: slot-coverage, lint-timers, lint-lexicon-ascii, lint-link-target-flags, verify-module --plano and --src, lint-servlet, ESLint resolution and exits, lint-vendor-floor, schema-risk, lint-write-path, the module-root members, triage-console |
| `disc-` | artifact discovery: a symlinked, unreadable, relative, absolute or trailing-slash root, which entries count |
| `fx-` | the `tests/fixtures/report-module` trees with the real members |

To re-record them and prove the port byte-identical:

```sh
git show a98c3357:build-n4-module-kit/toolbelt/report-module.sh > /tmp/rm/report-module.sh
memcap go/internal/lint/rules/golden/record/record.sh /tmp/rm/report-module.sh \
  go/internal/reportmodule/testdata /tmp/rm/out
diff -r go/internal/reportmodule/testdata /tmp/rm/out   # only the truth-* cases and README.md differ
```

The nine `cli-` cases that print the usage text also differ: the usage gained `--write-baseline`, `--no-baseline`
and the baseline paragraph (`baseline_messages.go`), which the bash tool never had. The baseline itself is pinned
by `baseline_test.go`, not by a recorded case.

`setup.sh` runs the script as `report-module.sh` of the same toolbelt copy; the members it runs are this
checkout's wrappers. The `fx-` cases therefore pin the current lint rows too: a lint change that alters a row
on those trees is re-recorded with it.

### Re-recorded through the Go tool

The modularity campaign M5 (2026-10-27) added the `lint-module-map` member and the `(module)  INFO  modularity`
row. The bash tool at `a98c3357` has neither, so the 104 cases that print the module members were re-recorded
through the Go tool (each case's `want` replaced by the replayed output) and checked by diff: every change is the
new `lint-module-map` row(s) (`PASS ... clean`, plus the real lint's `WARN ... MM1` row in the `fx-` cases), the new
INFO row and the summary line's PASS/WARN counts (verdict and exit unchanged). Their `@kind` still names the bash
recording they started from.

Kit backlog B6 (2026-10-27) added the `lint-vacuous-tests` module member. The 104 cases that print the module
members were re-recorded the same way and checked by a script that compared each old and new `want`: the exit
and stderr are unchanged, the only added lines are one `(module)  PASS|SKIP  lint-vacuous-tests ...` row (80 PASS
`clean` under stubs, 24 SKIP `no *.java under a srcTest/` from the real lint), nothing was removed or reordered
but the summary line, whose PASS/SKIP counts moved by exactly the added rows and whose verdict is unchanged.
`truth-vacuous-tests-member` pins the FAIL relay and `truth-vacuous-tests-envfault` the exit-3 env fault (an exit 3
whose text is not the noSource text is an ERROR row and exit 3; the summary verdict reads INCOMPLETE there, see
below).

Kit backlog B5.5 (2026-10-27) added four module members: `lint-permissions-xml` (FAIL/WARN, PASS verdict),
`lint-structural-tests`, `lint-logger-name` and `lint-adapter-cfg-default` (WARN only, no verdict row). The 106 cases
that print the module members were re-recorded through the Go tool (a temporary, uncommitted dump hook in
`golden.Runner`) and a script compared each old and new `want`: exit and stderr unchanged in every case, every line
that is not a new member row or the summary unchanged and in order, the summary's PASS/FAIL/WARN/SKIP counts moved
by exactly the added rows and its verdict unchanged. Added: `lint-permissions-xml` 97 PASS + 9 SKIP,
`lint-structural-tests` 24 SKIP, `lint-logger-name` 2 SKIP, `lint-adapter-cfg-default` 9 SKIP (a stub prints
nothing, so a WARN-only member adds no row there).

Kit backlog B10.8 (2026-10-28) added two per-artifact members after `lint-bformat-call`: `lint-charset-default`
(WARN rows relayed) and `lint-slot-default-type` (FAIL rows relayed), neither with a verdict row. The 26 cases that
print per-artifact members on an artifact without `src/` or with real sources were re-recorded through the Go tool (a
temporary, uncommitted dump hook in `golden.Runner` that wrote each replayed stdout) and a script compared each old
and new case: everything outside `want` unchanged, the exit line unchanged, every old line kept and in order, the
added lines only rows of the two new members (58 `SKIP ... no src/` each, and one real `WARN ... CD1` in
`fx-md5-cred-warn`, whose fixture calls `getBytes()`), and each summary's counts moved by exactly those rows with its
verdict unchanged. Under stubs a clean member prints nothing, so the other cases did not move.

Kit backlog B11.6 (2026-10-28) added three per-artifact members: `lint-lexicon-apostrophe` after
`lint-lexicon-ascii` (on the artifact directory, WARN rows relayed; a clean or lexicon-less artifact prints nothing)
and `lint-lifecycle-guard` and `lint-intrinsic-lock` after `lint-slot-default-type` (on `src/`, WARN rows relayed),
none with a verdict row. The 25 cases that moved were re-recorded the same way (a temporary, uncommitted dump hook in
`golden.Runner`) and a script compared each old and new case: exit line unchanged, every old line kept and in order,
the added lines only rows of the new members (58 `SKIP ... no src/` for each of the two source lints, no real row),
and each summary line changed only in its counts, verdict unchanged.

Since 2026-11-16 the cases that move this way are re-recorded with `memcap go test ./internal/reportmodule -update`
(`../../lint/rules/golden/record/README.md`, Re-recording through the Go port), which rewrites only the `want` and
`stderr` sections of the cases that differ; the temporary dump hooks above are no longer needed.

Issue #1159 (2026-11-26) added the per-artifact member `lint-property-accessors` after `lint-slot-default-type`
(FAIL rows relayed, no verdict row). The 24 cases that print per-artifact members were re-recorded with `-update`;
each diff adds `SKIP  lint-property-accessors  no src/` rows only and moves the summary's SKIP count by exactly
those rows, every exit line and verdict unchanged.

Issue #1326 (2026-12-11) added the per-artifact member `lint-no-forced-gc` after `lint-intrinsic-lock` (WARN rows relayed,
no verdict row). The 24 cases that print per-artifact members were re-recorded with `-update`; each diff adds
`SKIP  lint-no-forced-gc  no src/` rows only (57 rows) and moves the summary's SKIP count by exactly those rows, every
exit line and verdict unchanged.

Issues #1204, #1237, #1238, #1240, #1243 and #1246 (2026-12-12) added seven per-artifact members after `lint-no-forced-gc`, in
this order: `lint-unbounded-queue`, `lint-trust-all-tls`, `lint-alarm-recipient-swallow`, `lint-recoverable-recipient`,
`lint-context-unused`, `lint-edge-seed` and `lint-poll-no-ping`. The 24 cases that print per-artifact members were re-recorded with
`-update`; each diff adds `SKIP  <lint>  no src/` rows only (57 rows each) and moves the summary's SKIP count by exactly
those rows, every exit line and verdict unchanged. `lint-cert-expiry-alarm` (#1244) reads a station file and is in
`notInReport`, so it adds no row.

Issue #1205 (2026-12-12) added the per-artifact members `lint-async-blocking` and `lint-log-flood` after `lint-no-forced-gc`
(WARN rows relayed, no verdict row). The cases that print per-artifact members were re-recorded with `-update`; each diff
adds `SKIP  lint-async-blocking  no src/` and `SKIP  lint-log-flood  no src/` rows only (57 of each) and moves the
summary's SKIP count by exactly those rows, every exit line and verdict unchanged.

Issue #1207 (2026-12-12) added the per-artifact members `lint-spa-poll-rate` (a `-ux` part with an `rc/`) and
`lint-subscribe-in-loop` (every artifact), WARN rows relayed, no verdict row. The cases that print per-artifact members
were re-recorded with `-update`; each diff adds `SKIP  lint-subscribe-in-loop  no src/` (57 rows) and `SKIP
lint-spa-poll-rate  no src/rc/` (12 rows) only and moves the summary's SKIP count by exactly those rows, every exit
line and verdict unchanged.

Issue #1208 (2026-12-12) added the per-artifact members `lint-async-audit` (WARN rows) and `lint-no-audit-visible` (FAIL
rows, and a waived row as a WARN) after `lint-log-flood`. The cases that print per-artifact members were re-recorded with
`-update`; each diff adds `SKIP  lint-async-audit  no src/` and `SKIP  lint-no-audit-visible  no src/` rows only (57 of
each) and moves the summary's SKIP count by exactly those rows, every exit line and verdict unchanged.

Issues #1253, #1268 and #1265 (2026-12-12) added the per-artifact members `lint-code-link-check` and `lint-job-submit-in-callback`
(after `lint-poll-no-ping`, WARN rows relayed, no verdict row) and the per-module member `lint-cross-part-class` (before
`lint-ndriver-static-collection`). The 25 cases that print members were re-recorded with `-update`; each diff adds
`SKIP  <lint>  no src/` rows only (57 rows for each per-artifact lint, 3 `(module)` rows `no *.java under a -rt, -ux or -wb
part's src/` for the module one) and moves the summary's SKIP count by exactly those rows, every exit line and verdict unchanged.

Retro row B6 (2026-11-16) made the `schema-risk` SKIP row of an artifact without `.deploy-baseline` name the exact
command that creates it from the deployed commit (archive to a temporary tar, then `mkdir <artifact>/.deploy-baseline`
and extract, so a failed archive leaves no empty baseline). The 100 cases that print that row were re-recorded with
`-update` (twice, once per wording); each diff changes that row only (156 lines), every exit line and summary unchanged.
Run `-update` only while no Go source changes: a member wrapper that finds its binary older than a source tries to
rebuild it under the case's PATH (no Go) and records an env fault.

## Truth cases (`truth-*`)

Hand-kept expectations that differ from the bash tool on purpose: each one is a declared fix (retro
r10-report-module-go). They were produced through the Go tool after the fix and checked by hand.

### The `--ready` licence row

The `--ready` usage now names the FAIL licence row (a licence entry that is still the scaffold's `REPLACE THIS
FILE`). The nine `truth-cli-*` cases that print the usage text are the recorded `cli-` cases with that line added.

### Env-fault verdict (kit backlog run-3 fix-forward)

A member env fault (an `ERROR` row, exit 3) with no FAIL used to print the summary verdict `CLEAN`, as the bash
tool did, while the run exited 3. The verdict now reads `INCOMPLETE` there (a FAIL still reads `ISSUES`). The ten
cases that pinned the old word (`adv-exit-reasons`, `esl-kit-relative`, `lint-exit3-error`, `lt-exit3`, `tc-exit3`,
`truth-sc-no-pct`, `truth-vacuous-tests-envfault`, `vm-args-exit3`, `wp-env-empty`, `wp-env-first-line`) were
edited and checked by a script that compared each old and new case line by line: the only changed line is the
summary line, and only its last word, `CLEAN` -> `INCOMPLETE`. Those recorded cases therefore differ from the bash
recording at `a98c3357` in that word.

### A vendor/ link that leads nowhere (retro gate-followups-and-template-lints Δ4)

The report ran `lint-vendor-floor` only when `src/rc/vendor` resolved to a directory, so a `vendor/` symlink
that leads nowhere got no row and the report read `CLEAN`, while the lint itself exits 3 on it. The lint now
judges it: `truth-vf-dangling-vendor` pins the `ERROR  vendor-floor  env fault (exit 3)` row, and that an artifact
with no `vendor/`, or with a regular file of that name, still gets no `vendor-floor` row. No recorded case moved.

### INCOMPLETE names its cause (issue 1116)

The summary verdict `INCOMPLETE` now reads `INCOMPLETE (environment)` (a member env fault, an `ERROR` row),
`INCOMPLETE (module)` (a skipped floor check) or `INCOMPLETE (environment, module)`, and `ISSUES (+INCOMPLETE)` reads
`ISSUES (+INCOMPLETE (module))` (or with `environment, module`). Re-recorded with `go test ./internal/reportmodule
-update`; the 19 cases that moved each changed their summary line only (16 `INCOMPLETE` and 3 `ISSUES
(+INCOMPLETE)`: 11 environment, 4 module, 1 both, and ISSUES 2 module, 1 both), exits unchanged.
`verdict_cause_test.go` pins each cause and that the exit codes did not move.

Issue #1269 (2026-12-12) added the per-artifact member `lint-changed-self-write` (after `lint-job-submit-in-callback`, WARN rows
relayed, no verdict row). The 24 cases that print members were re-recorded with `-update`; each diff adds
`SKIP  lint-changed-self-write  no src/` rows only and moves the summary's SKIP count by exactly those rows, every exit line and
verdict unchanged.

Issue #1259 (2026-12-12) added the per-artifact member `lint-status-validity` (after `lint-changed-self-write`, WARN rows relayed, no verdict row). The cases that print members were re-recorded with `-update`; each diff adds `SKIP  lint-status-validity  no src/` rows only and moves the summary's SKIP count by exactly those rows, every exit line and verdict unchanged.

Issue #1261 (2026-12-12) added the per-artifact member `lint-bajascript-calls` (`-ux` artifacts, input `src/rc`, after
`lint-spa-poll-rate`, WARN rows relayed, no verdict row; a root with no `*.js` is clean, not an environment fault). The 7 cases
that have a `-ux` artifact were re-recorded with `-update`; each diff adds `SKIP  lint-bajascript-calls  no src/rc/` rows only
and moves the summary's SKIP count by exactly those rows, every exit line and verdict unchanged.

Issue #1251 (2026-12-12) added the per-artifact member `lint-async-arg-queue` (after `lint-async-audit`, WARN rows relayed, no verdict row). The cases that print members were re-recorded with `-update`; each diff adds `SKIP  lint-async-arg-queue  no src/` rows only and moves the summary's SKIP count by exactly those rows, every exit line and verdict unchanged.

Issue #1257 (2026-12-12) added the per-artifact member `lint-ord-target-context` (before `lint-service-types`, WARN and ADVISORY rows relayed, no verdict row). The cases that print members were re-recorded with `-update`; each diff adds `SKIP  lint-ord-target-context  no src/` rows only and moves the summary's SKIP count by exactly those rows, every exit line and verdict unchanged.

Issue #1254 (2026-12-12) added the per-artifact member `lint-dynamic-slot-store` (before `lint-service-types`, WARN rows relayed, no verdict row). The cases that print members were re-recorded with `-update`; each diff adds `SKIP  lint-dynamic-slot-store  no src/` rows only and moves the summary's SKIP count by exactly those rows, every exit line and verdict unchanged.

Issue #1209 (2026-12-12) added the per-artifact members `lint-history-null-context` (WARN rows relayed, no verdict row) and `lint-auditor-tamper` (FAIL rows relayed, no verdict row), both before `lint-service-types`. The cases that print members were re-recorded with `-update`; each diff adds `SKIP  <lint>  no src/` rows only and moves the summary's SKIP count by exactly those rows, every exit line and verdict unchanged.

Issue #1255 (2026-12-12) added the per-artifact member `lint-deprecated-api` (before `lint-service-types`): it takes the report's
`--target-version` as `--version`, relays its FAIL and WARN rows (no verdict row), and runs only when `--target-version` is given,
so no row of any case without it moved. The one case that gives it, `vm-args-exit3`, was re-recorded with `-update`: its diff adds
`SKIP  lint-deprecated-api  no src/` rows only and moves the summary's SKIP count by exactly those rows, its exit line and verdict unchanged.
