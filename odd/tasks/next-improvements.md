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

## Tasks
| ID | Specs | Status | Needs | Work and proof | Commit |
|---|---|---|---|---|---|
| T1 | S1 S3 | done | - | Defects in the context excerpt, cost output, timing report, cache key, usage exits and branch guard; one test each | d24638ae9 |
| T2 | S1 | done | T1 | Any-agent entry: root `AGENTS.md`, one active task in the handoff, one gate definition, a checked task index | 8c40d94dd |
| T3 | S2 | done | - | Issue forms with acceptance, reproduction, paths and test command; pull request template; `kit-ticket` area label | a5392a309 |
| T4 | S2 | done | - | #1752 duplicate-link verdict; #1753 citations resolve tracked files only | deabeb402 |
| T5 | S2 | open | - | #1744 empty part, #1745 skipped part, #1749 sibling drift, #1747 minimal service, placeholder licence text | |
| T6 | S1 | open | - | Matrices as data with a checker: module type coverage; Niagara version, CVE and fixed version | |
| T7 | S1 | open | T2 | Agent evaluation cases: same prompts and scoring for any agent | |
| T8 | S1 | open | - | MCP: per-station request budget with a cost per tool; Px BFormat validation; Px diff; history anomaly statistics | |
| T9 | S1 | open | - | Tested algorithm examples: run hours, tariff slots, sunrise and sunset | |
| T13 | S1 S5 | open | T2 | Fact checks: official sources reach the context packet; invented types, slots and BQL types fail a check | |
| T14 | S2 S5 | doing | - | Bug hunt in MCP, toolbelt and templates; our rules against the official 4.15.6.20 guides; fix what is reproduced | |
| T15 | S6 | doing | - | Deploy and backup bugs B1 B2 B3 B6 B7 B8 B9 B10 B11, one regression test each | |
| T16 | S6 | doing | - | Build mirror bugs B4 B5, one regression test each | |
| T10 | S3 | open | T1 T2 T3 T4 T5 | Merge `origin/main` (3 commits, root README removed), changelog, full CI with umask 022, gate table | |
| T11 | S3 | blocked | user | Push, pull request, merge, closing issues, installing the skill | |
| T12 | S3 | blocked | station | Live proof of the shipped MCP tools; authenticated MinimalDash; restored boot | |

Decisions for the user, not assumed: licence gate per host ID (#1743), lowerCamel module names (#1746), moving the
retention and metrics Python tools to Go.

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
