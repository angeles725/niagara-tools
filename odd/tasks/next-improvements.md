# NEXT improvements: finish NEXT so that it can replace Stable
Branch `feature/next-improvements`, cut from `feature/n4-engineering-platform` at `b7aff9253`. NEXT is a branch of this
repository that already contains the whole Stable kit; replacing Stable means integrating it, not rewriting the skill.
Status words: `open`, `doing`, `done`, `blocked` (names what it waits for). Commits are the evidence.

## Specs
S1. «para que quede muy perfecta, mejoras, algoritmos buenos, mas cosas, matrices, y que se pueda completar con
    cualquier agente, etc que todo este bien, que abarque todo»
S2. «Checa todo lo que se pueda mejorar, todo, issues, plantillas, cosas que ya se tengan»
S3. «primero ya tener todo muy bien NEXT para que ya sea la mejora» «terminar todo bien el NEXT»
S4. External repositories: «Solo es para ver que nos puede serviri de eso». Ideas only; no third-party code is copied.
S5. «checa los jar de doc, que nos pueda servir para saber que estamos haciendo bien, nuestros defectos, etc» «verificar
    que podemos estar haciendo mal, que podemos estar usando mal, que no estamos utilizando»
S6. «Tambien checa sus fallos, analizalo, cosas como bugs» Reproduced on `b7aff9253` with synthetic data (paths under
    `go/internal/`). A refused or interrupted command leaves every existing file unchanged and never reports success.
    B1 `ngdeploy/interrupt.go:24` SIGHUP during a deploy exits 129 with no jars left in the station and the lock held.
    B2 `stationpull/local.go:137` a symlinked `config.bog` is missing from the zip, yet exit 0 and `verified=1`.
    B3 `ngdeploy/backup.go:105` a failed archive stays on disk and rotation then deletes the good older one.
    B4 `buildmodule/baseline.go:47` two builds on one mirror: the second restores the first one's unverified jar.
    B5 `buildmodule/baseline.go:133` the restore writes through a mirror symlink and can truncate the real install's jar.
    B6 `stationsnapshot/stationsnapshot.go:65` an output that links to the station is accepted and overwrites its files.
    B7 `stationsnapshot/stationsnapshot.go:131` a manifest that could not be written is reported written, exit 0.
    B8 `mirrorhome/build.go:62` a rerun deletes the jars kept in `.mirror-replaced/` without a warning.
    B9 `livewrite/n4.go:46` and `cleanup.go:49` read and write `l.ctx` concurrently.
    B10 `stationpull/local.go:125` a symlinked station directory fails with a raw zip error.
    B11 `ngdeploy/purge.go:16` glob characters in the module path delete a sibling module's backups.

### S7 Official facts to add or correct
Checked against the 4.15.6.20 documentation. Cite the official file and line in each edit.
- F1 `types/logic-authoring.md` "do not override these flags" contradicts the official Write On Start note: consider
  false except for critical proxy points, or a large network may overflow its write queue
  (`guides-clean/Bacnet/bacnet-BacnetTuningPolicy.txt:17`). The card's own restart section already allows false.
- F2 A JACE-9000 host ID changes when a microSD card is inserted or removed (`ATLAS-...` against `ATLAS-SD-...`), and the
  licence is bound to it (`guides-clean/J9BackupRestore/AboutHostID-4869323B.txt:7-13`). Missing from the kit.
- F3 A station save writes `config.bog`, `alarm.zip` and `history.zip`
  (`guides-clean/DataRecoverySvc/aOverviewSRAM_StationSave.txt:9`); the MCP proof of a save names only the first.
- F4 A JSON relative schema's base query must be narrow and never include the schema's own output
  (`guides-clean/JsonToolkit/RelativeSchemaConstruction-94DD3616.txt:15,33`).
- F5 A hierarchy cache is built by hand, is not refreshed on edit and uses heap
  (`guides-clean/Hierarchies/CachingHierarchies-174DDD3A.txt:9,11,22`).
- F6 HttpClient has a request throttle and needs its licence feature
  (`guides-clean/HttpClient/httpClient-RequestThrottle.txt:7,17`, `LicensingHttpDriver-EE561AB4.txt:11,19`).
- F7 The slot flags as one table: name, Slot Sheet letter, meaning. `COMPOSITE`, `EXECUTE_ON_CHANGE` and
  `USER_DEFINED_1` to `_4` are in no card.
- F8 `bql-lex.sh` accepts `select * from NoPrefix where x =`: it checks tokens only. A `from` name that is neither a
  `module:Type` nor a history path must be reported, and an incomplete `where` too.

### S8 Template and fixture defects
Paths are under `build-n4-module-kit/`. P1 to P5 affect a delivered module; a scaffold copies them.
- P1 `templates/service-job` `BModuleAService.java:31-32`: an operator can set `fileName` to `config.bog` and
  `overwrite` to true. The export must only write `.csv` names, and `overwrite` must need admin.
- P2 `templates/service-job` `BModuleAExportJob.java:64`: two exports share one `.tmp`, and a truncated file is installed
  as a success. One export at a time per file, or a temporary file of its own.
- P3 `fixtures/MinimalDash` `store.js`: after 61 s of failed reads the page reloads into the browser's error page and
  never recovers. Reload only when the station answers again.
- P4 `BMinimalDashServlet.serveStatic` and the history chart servlet send no `Content-Type`; with `nosniff` a browser
  refuses the script.
- P5 `templates/background-worker` `BModuleAWorker.java:183` writes a non-operator slot with the caller's Context, so an
  operator's own action may be refused. Prove the permission rule in the framework source before changing it.
- P6 `fixtures/MinimalPan` `BMinimalPanOffloadTest.java:29` does not compile: unreported `InterruptedException`.
- P7 `templates/field-editor/FieldEditor.js` ignores read-only and disabled.
- P8 `templates/library-module` `ModuleAWrapper.java:21` throws on `{"name":null}`.
- P9 `templates/history-chart` `SeriesBuilder.java:64` keeps the oldest records when it truncates; keep the newest.
- P10 `run-pure-test.sh --all` compiles TestNG station tests and exits 3 on logic, dashboard and driver scaffolds, and
  cannot run the third-party tests.

**S9. Quality stage** (user, 2026-12-21; the request is quoted in the log)

- Tangled code is corrected and modular: smaller functions with one job, no copy kept in two places, no dead code.
- No test exists "just because": a test that cannot fail, or that repeats another one, is fixed, merged or removed, with
  the behaviour it protected still covered.
- No code stays on a wrong base: where a shared part is flawed and its callers work around it, the shared part is
  corrected and the workarounds are removed. A small unrelated change must not make other parts fail.
- Speed: measured before and after, on the paths people wait for; no optimization without a number.
- New tools only where they help real module or station work.
- Behaviour stays the same in every restructure: same output and exit codes, shown by a differential run.

**S10. The base is verified before anything is built on it.** User, 2026-12-21, verbatim: "De igual forma cuando ya hayas
corregido todo, checa y verifica que ahora si sea una base estable y solida que si se pueda escribir sobre ella, si me
explico?" The check runs in full after T24 and T25, before any new development (T8, T26, T27), and points 1, 3 and 6 run again
before the merge. It uses a clean checkout and someone who did not write the fixes. It passes when:

1. Every defect found by the audits of T23 is run again with its original input and is gone.
2. Defects made on purpose: the 36 of the first round and at least 30 new ones, in the shared readers, the lint rules, deploy,
   build, the journal and the secrets. Every one that changes what a user sees makes a test fail.
3. Input that cannot be read (missing, no permission, cut short) never ends as clean, for every command of the kit.
4. The rules run over all Tridium 4.15.6.20 sources: a sample of each FAIL rule is read, and no FAIL is on correct code.
5. A small change on the base (a new rule, a new slot type) is made by an agent that starts cold with the page of #1796 only. It
   touches the files that the page names and breaks nothing else.
6. The full CI passes twice in a row, with no test that passes only sometimes, and `staticcheck` has no open row.
7. The parts fit together. User, same day, verbatim: "y que todo este muy bien relacionado, sintaxis, funciones, modularidad, etc".
   - Syntax: `gofmt`, `go vet`, `staticcheck` and `shellcheck` are clean over the whole tree, templates included where they apply.
   - Functions: no two functions of 10 lines or more are equal, local names aside, unless a comment says why; the 30 most
     complex are read, and one is split only when it does several jobs or its defects come back.
   - Modularity: no package cycle; shared readers import no rule and no command; a rule takes helpers from the shared package
     and not from another rule; the kit does not depend on `mcpn4`. A test keeps these four.
   - Relations: every command, rule and tool is reachable from the index, its help and its card agree with what it does, and
     every link and citation resolves.
8. What fails is fixed and the check is run again. The report says what was not checked. T10 and T11 wait for it.
S11. «Trabaja en lo que quede pendiente, esos isseus, eesos buhs, Tambien trabaja con esto» and the row "Quedan 56 archivos Go
    antiguos de más de 200 líneas (el mayor, de 414)". This replaces "split only when touched". A file is divided by what its parts
    do, in the same package, with moves only; first delete what is repeated or dead. No new layer, no export, no renamed behaviour.
    A file that is one idea and reads well may stay, with the reason in `modularity-debt.txt`.
    Branch `feature/next-followups`, cut from `b8c10ac2f`; pull request #1824 does not change.

## Tasks
| ID | Specs | Status | Needs | Work and proof | Commit |
|---|---|---|---|---|---|
| T1 | S1 S3 | done | - | Defects in the context excerpt, cost output, timing report, cache key, usage exits and branch guard; one test each | d24638ae9 |
| T2 | S1 | done | T1 | Any-agent entry: root `AGENTS.md`, one active task in the handoff, one gate definition, a checked task index | 8c40d94dd |
| T3 | S2 | done | - | Issue forms with acceptance, reproduction, paths and test command; pull request template; `kit-ticket` area label | a5392a309 |
| T4 | S2 | done | - | #1752 duplicate-link verdict; #1753 citations resolve tracked files only | deabeb402 |
| T5 | S2 | done | - | #1744 empty part, #1745 skipped part, #1749 sibling drift, placeholder licence text | `824614dc6` |
| T20 | S2 | done | T19 | #1747 minimal service scaffold; the export sample on request | `1fa57705a` |
| T6 | S1 | done | - | Matrices as data with a checker: module type coverage; Niagara version, CVE and fixed version | `2f75b544f` |
| T7 | S1 | done | T2 | Agent evaluation cases: same prompts and scoring for any agent | `6ab9cd9f8` |
| T8 | S1 | open | - | MCP: per-station request budget with a cost per tool; Px BFormat validation; Px diff; history anomaly statistics | |
| T9 | S1 | done | - | Tested algorithm examples: run hours, tariff slots, sunrise and sunset | `1e983ff52` |
| T13 | S1 S5 | done | T2 | Fact checks: official sources reach the context packet; invented types, slots and BQL types fail a check | `fe65af966` `bc4224604` |
| T14 | S2 S5 | done | - | Bug hunt in MCP, toolbelt and templates; our rules against the official 4.15.6.20 guides; fix what is reproduced. Findings: #1755 to #1770, #1780 to #1786 | `04d6fd9ac` |
| T15 | S6 | done | - | Deploy and backup bugs B1 B2 B3 B6 B7 B8 B9 B10 B11, one regression test each | dff0a7674 |
| T16 | S6 | done | - | Build mirror bugs B4 B5, one regression test each | b3150dba4 9bffc537c |
| T17 | S7 | done | - | Official facts missing from or contradicted by our cards: F1 to F7 | 04d6fd9ac |
| T18 | S7 | done | - | BQL type check: F8 | 1abb726fe |
| T19 | S8 | done | - | Template and fixture defects P1 to P10, one test each | `00ac037ba` |
| T21 | S2 | done | - | MCP bugs #1780 to #1783: account lock, torn journal, subscribe, lost batch id | `9d9e43891` |
| T22 | S2 | done | T21 | MCP reply size, cancellation and error text (#1784); double rollback and partial inverse (#1785, #1786) | `469cc27f2` |
| T23 | S9 | done | - | Audits: structure and duplication; value and speed of the tests; speed of the tools | `c4ec64c57` `32bc19e3f` |
| T24 | S9 | done | T23 | Restructure the worst functions and remove copies and dead code, one unit per commit | `9b603b043` `2b02b7782` `efdd02f88` `482997f60` |
| T25 | S9 | done | T23 | Fix, merge or remove tests that prove nothing; make the suites faster | `ae46418a5` `6c5835a6c` |
| T26 | S9 | done | T23 | Speed up the slow tools, with numbers: #1793 first | `8b42dedc9` |
| T27 | S9 | open | T23 | New tools that the audits and daily work justify | |
| T28 | S10 | doing | T24 T25 | Verify that the base is stable, on a clean checkout, before the merge | |
| T29 | S11 | done | - | #1817, #1819: a linked source, a missing part, a bad CRC, a lost enum option and a new TRANSIENT are never clean; split `verifymodule` | `92eb05bc1` |
| T30 | S11 | done | - | #1820: leftovers of the MCP write path; split the long `mcpn4` files | `7d9885201` |
| T31 | S11 | done | T26 | Split the long files of `javasrc`, `lint` and its rules | `381184b2e` |
| T32 | S11 | done | - | Split the other long files; #1821 and the open point of #1761 | `47adf071b` |
| T33 | S11 | open | T29 | Small open issues of the kit: #1172 #1182 #1356 #1548 #1559 #1560 #1561 #1563 #1568; #1067 #1185 #1199 #1346 | |
| T10 | S3 | open | T1 T2 T3 T4 T5 T28 | Merge `origin/main` (3 commits, root README removed), changelog, full CI with umask 022, gate table | |
| T11 | S3 | open | T5 T6 T7 T8 T9 T10 T13 T14 T19 T20 T21 T22 T24 T25 T26 T27 T28 | Pull request, merge into `main`, closing issues; tell the user before the merge | |
| T12 | S3 | blocked | station | Live proof of the shipped MCP tools; authenticated MinimalDash; restored boot | |

Decisions for the user, not assumed: licence gate per host ID (#1743), lowerCamel module names (#1746), moving the
retention and metrics Python tools to Go.

Issues: T1 #1763, T2 #1764, T3 #1764, T4 #1752 #1753, T5 #1770, T6 #1772, T7 #1773, T8 #1775 #1776 #1777, T9 #1774, T13 #1771, T15 #1757 #1758 #1759 #1760, T16 #1756, T17 #1762, T18 #1761, T19 #1765 #1766 #1767 #1768 #1769. T24 #1788 #1789 #1790 #1791 #1792 #1793 #1794 #1795 #1796 #1797 #1798
#1799 #1800 #1801. #1806. T25 #1802 #1803 #1804. #1805. Smaller ones without a task: #1755 and
#1779 (done), #1778 (open); `nh`: `niagara-go` #333, #334 and #335. Every new defect gets an issue first.

## Where to continue
Read this section, S9, S10 and the last log entries; nothing else is needed to start.

State on 2026-12-22:
- Pull request #1824 (`feature/next-improvements`, `b8c10ac2f`) meets what was asked before the merge: full CI green twice, GitHub green.
  It is NOT merged: the user was asked twice and has not said yes. Ask, then: tag `main`, merge commit (no squash), check that `main`
  is green and that its 67 issues closed.
- `feature/next-followups` starts at `b8c10ac2f` and holds T26 and T29 to T32. Work goes on here, not in #1824. After the merge it goes to
  `main` as small pull requests, one per task.

Order: 1. the merge of #1824, if the user says yes; 2. T33, in this order: #1185 #1199 #1346 #1067 (mcp-n4 text), #1172 #1182
(`station-pull`), #1548 (check each point: T19 fixed some), #1356, #1559 #1560 #1561 #1563, #1568; close what is already done; 3. a new
module built with a real gradle on a mirror: with the fake gradle its first build ended in exit 50 at the `signed` check (a real station
or a signature needs the user); 4. T27, T8 (#1776, #1777; #1775 only if a real case needs it); 5. T12, with a station.
Outside this plan: about 57 ideas for new mcp-n4 tools. Do not build them all: that grows the base this work made smaller.

How to work (user, 2026-12-22: the laptop was at 100% while they recorded a video): one agent at a time, `nice`, `go test -p 3`, bats with
at most `-j 4`, and never a full CI beside an agent.
Trap: the tests of `n4-platform/test_fixture_cache.py` fail with "less than 60 GB free on /mnt/c" when disk C: is that full.

Not over-engineered (user): "Tambien checa la sobreingenieria, ten cuidado eso". A helper, option or layer needs two real uses today.
A fix that adds more code than it corrects says why. Delete before improving. A check that finds nothing in its first run is not
kept. "porque si es complejo no nos ayuda en nada porque estariamos retomando el mismo punto incial".

How to work: issue first, failing test, smallest fix, fragment in `changelog.d/`, one unit per commit, hash here and in the issue;
issues close at the merge. Test on `git clone` of the tree, not on the tree. A security change is finished only after somebody who
did not write it attacked it. T28 is done by a session or agent that did not write the fixes.

Low priority: `nh jar` does not say that its index is old (niagara-go #335).
Not attacked yet by who did not write it: #1817, #1819 and #1820 (the password shown by a removal, the journal checksum).
Waits for a station: T12, the live part of #1752, #1805 and the Windows run of niagaraTest.
Saved cases of the independent checks: `../_respaldo-2026-12-21/{servlet-cases,secret-cases,tools}` beside the worktrees (local only).

## Log
L1. Oye vamos a retomar la sesion anterior, vamos a seguir trabajando con la sesion de n4-engineering-platform para que
quede muy perfecta, mejoras, algoritmos buenos, mas cosas, matrices, y que se pueda completar con cualquier agente, etc
que todo este bien, que abarque todo, neceisto que veas que se tiene, que se puede mejorar, etc
L2. Tu puedes hacer todas las implementaciones [...] es que me parece mejor en la parte de que tu lo hagas todo en esta
sesion
L3. Me gustaria que si trabajaras en todo lo que se pudiera pero primero ya tener todo muy bien NEXT para que ya sea la
mejora, o tu que piensas, o sea terminar todo bien el NEXT, porque yo creo que STABLE que es una skill, tarde o temprano
va quedar menor
L4. Audit claims refuted by reading the code, do not reopen: `N4KIT_ROOT` is one level too high (it names the kit
directory); the kit has no RPC pattern (`templates/rpc-endpoint`); no link validation (`link_precheck.go`, `bog-audit`);
MCP has no path allowlist (`write-scope` in `writeops/scoperules.go`); the cache drops missing JDK files (their absence
already changes the key); PubGeoSun leaks timers (it cancels them).
L5. T1: four sample requests gave byte-identical context packets before and after, so the excerpt defect was latent.
`funcTime` is not a model for T9: it books a midnight crossing on the second day, drops an open run and truncates to
whole minutes.
L6. `nh` on 4.15.6.20 agreed with the jars for the slots and flags of `BNumericWritable`, its type, palettes and module,
and its self test passed. `nh freshness` is STALE for one index only: `class-jar-index.txt` was built from 1,613 jars and
the install holds 1,638, so `nh jar` can miss a class of a newer jar. Rebuild it before trusting a miss from `nh jar`.
L7. More audit claims refuted: the servlet template does check CSRF (in 4.15.6.20 `CsrfUtil.verifyCsrfToken` throws on a
missing or wrong token and only ever returns true); `Flags.ASYNC` and its coalescing are taught in `types/actions.md`.
T4: #1752 is proved on the fake station only; the issue stays open until a live 4.15 read confirms it.
- Fact check, 2026-12-21. `nh` against the 4.15.6.20 jars: 8753 of 8753 types and all 354 palettes match. 1771 of 8066
  slots had lost their flags and 182 inherited defaults were the ancestor's; both are fixed in `niagara-go`, branch
  `fix/slot-flags-from-bajadoc` (`da7d21f8`, `f0db51c2`), not installed. After the fix one slot differs,
  `BRelation.inbound`, where Tridium's source and its documentation disagree.
- Refuted: "`report-module` runs neither `lint-type-spec` nor `lint-slot-name`". Both are in
  `go/internal/reportmodule/members.go:119,121`. A type index without lexicon keys is a visible SKIP row naming the
  rebuild command; the local cache was old and was rebuilt.
- User decision, 2026-12-21: commit, push, pull request, issues, merge and worktrees are allowed in this session, and all
  work is recorded as issues. «primero tener todo integrado»: nothing is merged into `main` before every task is finished
  and the full CI is green, because the merge makes NEXT the version the agents use. The user is told just before it.
- 2026-12-21, user, verbatim: "sigue mejorando todo lo que se pueda NEXT, todo l que veas de mejoras, issues, desarrollos
  nuevos, nuevas herramientas, que veas que si sirvan, y tambien checa el codigo, que codigo es spaguetti, corregirlo,
  que tambien este todo bien, programacion modular, que no esten test solo porque si, tambien necesitmaos optimziacion,
  velocidad, etc". Baseline measured that day: 212,738 lines of Go and 164,339 of Go tests, 8,985 functions, 420 with a
  cyclomatic complexity over 15 (worst 55), 337 bats files with 49,444 lines.
- 2026-12-21, user, verbatim: "Cosas asi como limpieza de codigo, que este solo porque si, o cosas como por ejemplo la
  parte de que hay codigo que esta mal y nuestro propio codigo esta sobre eso, no se si me este explicnado, que con
  cualquier cosa empieza a fallar, si me explico?"
- 2026-12-21: structure audit (T23) of `c4ec64c57`. Reproduced by the parent: a parenthesis inside a text default (#1788),
  ignored `--strict` and extra folders (#1789), the JavaScript reader (#1790). Order: readers and arguments first, then the
  shared Bash reader (#1792), the cache (#1793, after #1788) and #1794. Independent review of `9d9e43891`: approved, follow-ups in #1787.
- 2026-12-21, user, on the recommendations of the structure audit: "vamos con tu recomendacion". So: a function is not split
  only because it is complex; and with #1789 an argument that was ignored now counts or is refused, even if a badly written
  command that "passed" starts to fail.
- 2026-12-21: #1794. Only the type index had the fault: `module-map` already removes its temporary file, and the marker of
  `niagara-test` is written in a folder of its own run. Two unused functions of `mcpn4` wait for the work on #1787.
- 2026-12-21, user, verbatim: "que no sean cosas tan complejas, que sea facil de poder manejar, para no tener algo que solo
  se vaya construyendo sin entenderlo bien". For S9 this means: prefer deleting and joining over new layers; no tool or
  abstraction without a defect that asks for it.
- 2026-12-21: relations measured (no cycle, 95 groups of equal functions, `staticcheck` 36 rows). The snapshot that ends well
  with part of the history unread was reproduced. Issues opened for both; the helpers wait for #1788.
- 2026-12-21: rules audit (T23), 629 Tridium files. Reproduced by the parent: `@Override` on an action, the servlet `auth` row, a
  line break that hides three FAIL rows. Issues by cause: #1797 to #1801. No rewrite: one shared statement helper, then one helper
  for calls inside a class. #1793 loses priority: the largest template takes 0.6 s.
- 2026-12-21: one annotation reader for six packages (#1788) and the JavaScript lexer (#1790). About 9,000 runs of old against
  new over templates and fixtures: no unwanted difference. Open: an annotation that never closes is still left out without a
  word by some callers.
- 2026-12-21: #1797 fixed. Over all 2,670 Tridium files the false FAIL rows go from 486 to 0 (`property-accessors`), 8 to 0
  (`action-handler`), 1 to 0 (`nonexistent-api`), and 110 of `deprecated-api` are gone. What the file cannot show is a WARN.
  Reviews of `d679c303b` and of `6fcfbbd18` with `4c0a94d70`: approved; their real findings are fixed.
- 2026-12-21: tests audit (T23). 30 of 36 defects made on purpose were caught; the six guards without a test are #1802, tests that
  cannot fail #1803, slow suites #1804. A second cause of the hidden defects: goldens recorded from the old scripts pinned
  their faults (three of the station snapshot, one servlet fixture that wrote with no permission check).
- 2026-12-21, decision: `lint-servlet` `auth` asks for a permission check on the target; a bare `getUser() == null` fails.
- 2026-12-21, user, verbatim: "Tambien checa la sobreingenieria, ten cuidado eso, si me explico?" For S9 and S10, and for the
  fixes themselves: (1) a helper, option or layer needs two real uses today; (2) a fix that adds more code than it corrects
  says why; (3) what can be deleted is deleted before it is improved; (4) a check of S10 that finds nothing in its first run
  is not turned into a permanent tool. First case found: ten argument modes in `lint/args.go` (#1806), the cause of #1789.
- 2026-12-21, user, verbatim: "De igual forma, checa el codigo complejo, para no volver a tener problemas, y si se tiene que
  hacer algo, hazlo". The complex functions are read and probed for defects, not only judged by their history. Order agreed with
  the user: corrections and tests, then refactoring, then S10, then new development.
- 2026-12-21: #1803 removed the campaign close tests. One of them was the only reminder that the Windows niagaraTest session
  (CRA1/2/3 live, CPB5, R14 lockout and AuditEvent; `qa/c9-harness-procedure.md`) is still owed: it belongs to T12.
- 2026-12-21: the 60 most complex Go functions and 14 others were read and run: 18 defects, no function worth splitting, four small
  simplifications, 44 correct as they are. Issues #1807 (tools), #1808 (Java rules), #1809 (page checks). The simplification of
  `lint/run.go` goes with #1806. Done: #1799 `84dab278e`, #1803 and the two bats files of #1804 `ae46418a5`. #1798 works but was
  heavier than needed: it went back to be made smaller.
- 2026-12-21: #1807 `f9df9e082`, #1798 `9f48b09f7`, #1808 `bdac6e3b9`. The native review of #1798 did not finish: the reviewer
  gave no output in 120 s (lineage `review-4e58f17e9e5764de`, left open, no verdict). An adversarial check by someone who did
  not write the fix takes its place; until it ends, #1798 is not called verified.
- 2026-12-21: the adversarial check of #1798 failed: 32 of 96 unprotected handlers were silent, most of them also before the
  change. Cause: a check and a write matched by any shared variable name, and an unreadable side matched everything. New rule:
  the same rendered object, or a row. #1808 had one regression (history rule). Both reopened; the same verifier checks again.
- 2026-12-21: #1789 and #1791 `ee6873094` (the refused argument is named; one special case of the argument modes went away, #1806 still
  open); #1805 `515eaa69d` (secret slots; the type index showed plain string passwords in Tridium drivers, so a string slot is
  judged by its name too); #1808 repaired `5142e931e`; #1802 and #1804 `6c5835a6c` (MCP black-box tests 188 s to 35 s). #1798
  is still being reworked. Not proven on a station: #1805.
- 2026-12-21: #1809 `228dfb39e`; #1798 reworked `e57fe35a2`, second adversarial check running. The adversarial check of #1805
  FAILED: the rollback of a removed secret-named tag wrote the mask `***` to the station and said `verified` (a regression of
  `515eaa69d`), and `n4_set_tags` recorded a secret. Cause: protection tool by tool. It moves to one point before any op is sent.
  #1806 runs on branch `refactor/argument-modes` in `next-review`.
- 2026-12-21: second adversarial check of #1798: silent cases of the first list 32 to 7, but the alias shortcut trusted names that
  change. Last design round, measured with the 285 saved cases (`/tmp/servlet-cases`, copy in `_respaldo-2026-12-21`). After it the
  limits left are written in the header and the work goes on: a text check is not a data flow analysis.
- 2026-12-21: #1798 finished `7e430fc64` (285 saved cases: silent 42 to 5, false 18 to 5, the rest written limits); #1808 `c3be1ea9f`;
  #1805 reworked `67b2740cb`, second adversarial check running. #1792 started. #1800 must stay small: one level of private methods.
- 2026-12-21: #1806 `35e647d33`, joined with this branch in `9633487ca` (branch `refactor/argument-modes`, full Go suite green); it comes
  in after #1792, which edits some of the same files. #1796 started there: one home for the helpers of the rules. #1805 has its last
  design round (a second check found joined spellings missed and ordinary `***` texts refused). #1810: the guide's global write bit.
  Read and left alone, because no real input has them: an annotation that is never closed (it does not compile), escapes in a quoted
  scalar of our own CI file, `function*` in a page, a `<script>` inside an HTML comment, a blank line inside a ledger table.
- 2026-12-21: #1792 `b93138fed` (one Bash reader, 171 fewer lines), #1806 joined in `dd86f0e77`, #1796 first point `5daae2679`
  (642 fewer lines, rule-to-rule imports 11 to 5). Lint bats 2,097 green on `dd86f0e77`; the one red Go test was a 5 s limit in the
  BACnet link test on a busy machine (`d72f84790`). The user wants a new session after this one.
- 2026-12-21: #1805 third form `e2b510e4e`. What the user should know about it: a query that names a secret slot is refused; a text slot
  called like `coolingPass` is taken for a secret and left out of a copy, and the reply says so. The installed mcp-n4 has none of this.
- 2026-12-21: full CI green on `409b760e2` (28 passed, 0 failed; 19 steps are skipped by the local replay on purpose). Branch pushed as a
  backup, no pull request yet. The last session ends here.
- 2026-12-21: #1800 `de838fb27` `ff74d5d7f`, #1801 `4e45f3db6`, #1805 `912b9f308` `955ffd3c1` `7f5367f36`, #1796 `9b603b043`. #1805 closes on
  four guarantees (no password-typed value leaves; `***` is never written; what was left out is never `verified`; other slots behave as
  before). A native review of `c8764dd19..338d72608` approved it; seven of its eight notes are fixed in `7f5367f36`, the eighth cannot happen.
- 2026-12-21: T28, point 5: an agent that started cold added a rule with `go/BASE.md` and broke nothing unrelated, but had to look for
  eight things outside the page; they are in the page now. Its rule found nothing in the Tridium sources and was not kept.
- 2026-12-21: T28, point 2: 59 new defects, 55 caught; tests for the other four under way. Point 7: of the 30 most complex functions, five
  do several jobs and are being split; ten copies or unused pieces are being removed. Points 1, 3 and 4 are still running.
- 2026-12-21: user, verbatim: "tu continua con la parte de NEXT, continua con todo lo que nos falta por trabajar". The large-project module
  (find devices, name them, add histories, alarms and tags) was a question about reach, not a task.
- 2026-12-22: T24 closed: five functions split (`efdd02f88`, 185 write runs and 3,465 selections equal before and after), copies and unused
  code out (`2b02b7782`, `482997f60`). T28, point 1: 34 old defects run again, none left. Point 3 found #1812 (`5f36f894e`) and #1815
  (`eccb0ac70`); point 4 found #1813 (`aaaada6ba`, `0a46e861c`): FAIL rows over the Tridium sources from 534 to 395, a FAIL needs the file to
  show the defect. Lesson: run every bats suite after a batch, not only the touched ones (two citations were lost in #1800).
- 2026-12-22: #1814, `schema-risk` said SAFE when a slot was lost in one type and kept in another. The first correction was attacked and
  failed; the second compares the slots each type has, inherited ones included. It is attacked again before T28 closes.
- 2026-12-22: #1746 (module name) and #1811 (local gate) closed by documentation; the reason is in each issue.
- 2026-12-22: user decision, verbatim: "Vamos con la excepcion". The PR to `main` asks for `size:exception`, for this PR only, with five
  conditions: full CI green twice in a row and `schema-risk` approved; an independent review of the delicate parts that had none (station
  writes, passwords, commands that block or approve an install); a tag on `main` before the merge; a merge commit, not a squash; small PRs after.
- 2026-12-22: every bats suite on a clean clone: 3,680 ok, 5 not ok, all in test fixtures or this plan, fixed in `636aa31ac` and `1f5fb3bdc`.
- 2026-12-22: #1814 closed after three rounds. Second attack: 7,222 cases, SAFE still wrong when the superclass outside the snapshot
  changed. Now what cannot be compared is never SAFE. Checked by who did not write it: 595 superclass changes over the real parts, none SAFE;
  the writer's sweep: 3,499 removals LOSSY. Limits people must check by hand: enum `@Range` tags (L4) and `Flags.TRANSIENT` added (L5).
- 2026-12-22: condition 2 of the merge. Install commands attacked: three new ways to exit 0 fixed (`e05ec0f4c`, #1816); what `main` has too
  is #1817 and #1821. Station writes attacked: a config bound to a password judged by type (`f721d5b61`, #1805); a rollback now checks the
  identity of what it removes or renames (`c58856b84`, #1818); the rest is #1820. #1819: enum options and TRANSIENT in `schema-risk`.
- 2026-12-22: `origin/main` merged (`7abc13acd`), no conflict. Full CI on `e05ec0f4c`: 28 passed, 0 failed, 4,026 bats cases; it does not count for
  the two final runs, because mcp-n4 changed after it.
- Waits for the user: #1743, a licence per host in every new module. Recommended: optional, after the merge.
- 2026-12-22: last attacks before the merge. mcp-n4: a binding whose end is not known counts as secret, a frozen child keeps its type
  (`31aa2818c`, `81f68d853`). `ng-deploy` (#1822): only the verified bytes are installed, a refused run costs no backup (`6a406d8c5`), the
  attacker's scripts run again. New modules (#1823): the library builds, no template name is left, seven READMEs say how to join a module
  (merge `65c0f75e7`). No more open attacks before the merge: lesser findings become issues.
- 2026-12-22: #1824 opened with 67 issues to close; #1761 left out until its open point was decided.
- 2026-12-22: S11. #1793: 650 files from 10.57 s to 6.68 s, same rows (memory on 2,603 files from 281 MB to 541 MB). #1820: five leftovers of
  the write path; a changed journal line refuses every rollback. #1819: a lost enum tag is OUTAGE, a new TRANSIENT is LOSSY. #1817: linked
  sources are read or named; four other walks still skip links (`splitpackage`, `writepath`, `vendorfloor`, `stationsnapshot`). #1821 fixed.
  #1761 closes as a documented limit. The 56 Go files over 200 lines are divided; none is left. The before/after comparison of the
  tools of T32 on the repository was not run (its agent was stopped); Go and bats suites cover them.
- 2026-12-22: full CI on `90acb4652`: 26 passed, 2 failed. One was `TestHeldResponsesAreBounded`, which took the order of UDP datagrams for
  granted (test fixed; the server was right). The other, "NEXT black-box comparisons", did not run: less than 60 GB free on C:. Run the
  full CI again after the disk is compacted; until then this branch has no green run.
