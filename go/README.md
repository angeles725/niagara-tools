# niagara-tools Go module

Stdlib-only Go behind the kit's thin shell wrappers. A wrapper sources `go-tool.sh`, whose `go_tool_bin`
rebuilds `bin/<tool>` when the content of a Go source changed (the sha256 stamp `bin/.<tool>.srchash`; a `touch`, a
rebase or a checkout that leaves the content alone costs nothing), then execs it. The binary lives once per source
hash in `${XDG_CACHE_HOME:-~/.cache}/niagara-tools/bin/<hash>/`; `bin/<tool>` is a link to it. CI runs gofmt, vet,
test and `go build -o bin/ ./cmd/...`.

## Layout

| Path | Holds |
|---|---|
| `cmd/<tool>/` | a thin `main` that calls one package's entry point; no logic |
| `internal/cli/` | injectable stdio (`cli.Stdio`) and the `cli.Main` signature every command uses |
| `internal/gitcmd/` | the only place a tool starts git. `Command{Dir, Env, Stderr}.Run(args...)` returns a `Result`: the stdout byte for byte, git's exit code (`NotExited` when it could not be started or a signal ended it) and the error, with `OK()` (exit 0) and `Started()` (git answered, whatever it answered). `Dir` is passed as `-C`, an empty one runs `git <args>` in the process directory; `Env` entries are added to the process environment for that run only. `Run(dir, errTo, args...)` is the short form (stdout, exited 0). `gitcmdtest/` is the fake git of the callers' tests: the test binary under the name git (`ServeFake` in `TestMain`), which records argv, environment and directory of every start and answers with a scripted stdout, stderr and exit code |
| `internal/strerror/` | `Text`: an OS error as C `strerror()` words it in the C locale, and `FindQuote`: a path as GNU find quotes it in that locale (the text find and awk print), shared by `lint` and `jarversion` |
| `internal/javasrc/` | the Java scanner only: `Strip` (and `StripComments`, which also returns each line's comment text), `Methods`, `Lines`, `BlankLiterals` and `BlankLine` (literal contents blanked, quotes kept), `MaskLiterals` (the same contents replaced by blanks, line lengths kept), `AnnotationSkip` (an annotation and its argument list read past char by char), `NiagaraProperties` (each `@NiagaraProperty` annotation joined to its balanced `)`) over `Annotations`, the one reader of slot annotations, `Tokens` (Strip output as tokens, a literal or text block one token), `Decls` (the method and constructor bodies of each class body, with class, parameter types and `@Override`), `Statements` and `Shape` (a body's statement count and normalized token sequence), `Unescape` (the \\ \" \' \` escapes of a literal's text read) — the lint rules share these — and `File` (one file's lines plus its scan results, computed once; `File.Marker`: a Slot-o-Matic `RegionBegin`/`RegionEnd` marker inside a comment, never in a literal) |
| `internal/jssrc/` | the JavaScript tokenizer only: `Tokens` (comments dropped; strings, template literals with their `${...}` nesting and regex literals as single tokens, each with its line; a template's `Subs` hold each substitution's tokens), `Code`, `HTMLScripts`, and over tokens `Match` (each bracket's closer), `Expr` (where an expression ends, ASI included) and `Bindings` / `Lookup` (lexical const/let/var, parameter and for-of names with the token range each is visible in), for a rule that reads `rc/**/*.js` or a page's scripts |
| `internal/props/` | `Read`: a `.properties` file as `java.util.Properties.load` reads it (continuations, `#`/`!` comments, `=`/`:`/space separators, escapes), each entry with the line it starts on |
| `internal/lint/` | the lint engine: `Rule` (per file), `TreeRule` (all the files under a root at once), `Finding` + `Row()`, `Parse` (the `awk_lint_parse` modes `One`/`First`/`Each`/`Raw`, plus `Exact`: one argument, no flag parsed, and `Leading`: only a first `--strict` is a flag, as a bash lint's `[ "${1:-}" = "--strict" ] && shift`), `Walk` (the fail-closed walk of toolbelt/lib/scan-files.sh; dot and `*-worktrees` sub-directories are never entered; a `Selection` takes find `-name` patterns, `Except` (`-not -name`), `Paths` (`-path` on the file) and `PrunePaths` (`--prune-path`)), `Run` (exit 0 / 1 on a FAIL row or a WARN/FAIL row under `--strict` / 3 env, which wins over 1; PASS and ADVISORY rows never count) and `Command` (n4lint) |
| `internal/lint/gradledeps.go` | `DeclaredDeps`: the module names a `*.gradle.kts` token stream declares (`api`, `nre`, `implementation` with a `":X"` or `project(":X")` argument, comments and string contents no code); the one reader, called by verify-module's phantom-dep check and by lint-ntpl-manifest-deps |
| `internal/modulejars/` | `Names` and `Regular`: the one reader of an installation's `modules/` (the non-dot `*.jar` entries in name order; `Regular` keeps a regular file, a link followed, and drops a dangling link or a directory; a directory that cannot be listed is the error, never an empty list); read by mirror-niagara-home, preflight's jar-lock check and lint-ntpl-manifest-deps, which each keep only the predicate that is theirs |
| `internal/lint/rules/<rule>/` | one lint rule: its `Check`, its `Spec()` and its table tests |
| `internal/lint/rules/` | `All()`, the list of registered rules |
| `internal/htmltext/` | Python's text layer for the HTML-text lints, byte for byte as CPython 3.15: `Decode` (an `errors="replace"` text read with universal newlines), `Unescape` (`html.unescape`), `DropMarkup` (a page's text with script/style/comments/tags, plus any named elements, dropped and its line numbers kept) and the `str` facts and folds generated from Python's `unicodedata` into `unicode.txt` (`IsSpace`, `IsAlnum`, `IsDecimal`, `IsWord`, `StripMarks`, `CaseFold`, `Strip`, `CollapseSpace`; `HTMLTEXT_PARITY=1` checks the table against a matching python3, `HTMLTEXT_REGEN=1` rewrites it) |
| `internal/xmlsrc/` | the XML scanner the XML and `.bog` lints share: `Open` (a zipped `.bog` is read through the same call) and `Parse` return a well-formed `Doc` or a positioned `*Error`; `Doc.Elements`, `Find`, `Children`, `Text`, `Element.Attr`, `Element.Empty` (written as `<name/>`) and `UnescapeName` (`.bog` slot names) |
| `internal/ktssrc/` | the Kotlin scanner the `*.gradle.kts` lints share: `Tokens` (identifiers, `"..."` and `"""..."""` strings with their `$x`/`${...}` templates, chars, numbers, punctuation; `//` and nested `/* */` comments dropped; each with its byte span) or a line-numbered `*Error`, and `Code`, the tokens back as code lines (comments gone, literals reduced to their quotes) for a line-wise match; used by lint-uberjar-api-conflict and lint-structure L14/L15; `TestSweepRealFiles` (`KTSSRC_SWEEP_ROOTS`) reads real build scripts |
| `internal/signblock/` | `Parts`: the one Go table of the root signing-block requirements (pinned entry by entry by its test; `tests/lint-structure.bats` LS15-sync fails on a second copy) and `Missing` (the parts no code line matches), read by lint-structure L15 and preflight sample-sign |
| `internal/preflight/` + `cmd/preflight/` | the BUILD-LOOP §0.b environment preflight of `toolbelt/preflight.sh` (win-path, jdk8, plugin-pin, jar-lock, version-drift, `--sample` rows, the `--toolchains` row that reads `gradlew -q javaToolchains`): one func per check in `checks`; lsof, `java -version`, `df` and `gradlew` run through the injectable `Host`; `testdata/*.txt` are golden runs recorded from the bash script by `rules/golden/record/record.sh` and replayed by `golden.Runner` |
| `internal/buildmodule/` + `cmd/build-module/` | the build chain of `toolbelt/build.sh` (preflight, gradle on Java 8, Slot-o-Matic skip check, deployed-baseline drift gate, verify gate, report-module): `steps` in `command.go` is the chain and each step has a file of its own (`options`, `inputs`, `location`, `profiles`, `gradleconf`, `mirror`, `baseline`, `gradle`, `diagnose`, `drift`, `gate`); exit codes, messages and patterns are data files (`exit.go`, `messages.go`, `patterns.go`, `usage.txt`); the scripts it runs come from `$BUILD_MODULE_TOOLBELT`, the directory of the invoked `build.sh` |
| `internal/ngdeploy/` + `cmd/ng-deploy/` | the deploy of `scripts/ng-deploy.sh` (backup, slotomatic reminder and run, gradle build, version-bump and schema-risk prechecks, type-count and cache-buster verify, verify-module gate, copy, deploy record): `phases` in `command.go` is the deploy and each phase has a file of its own (`options`, `envload`, `config`, `home` with `lock` (one run at a time per modules directory) and `settle`: the refusal of a `NIAGARA_HOME` that is not a mirror and the module's jars in `<NIAGARA_HOME>/modules` moved aside before the build and put back when the deploy stops, `backup`, `purge`, `annotations`, `slotomatic`, `build`, `version` with `jarcontent` (what two builds of the same sources differ in), `schema`, `verify`, `gate`, `copy`, `record`, `nextsteps`: the table of closing lines of a deploy that went through); exit codes, messages, patterns and the usage text are data files (`exit.go`, `messages.go` with `messages_copy.go` and `messages_home.go`, `patterns.go`, `usage.txt`); every command it runs goes through `proc.go`; VERSION and the default verify-module and schema-risk tools are found from `$NG_DEPLOY_SCRIPT`, the invoked `ng-deploy.sh` |
| `internal/envfile/` | `Load` and `Parse`: an operator env file read without a shell, as the plain assignments a bash `source` would run (`KEY=value`, `export KEY=value`, quotes, comments), with `$NAME`, `${NAME}` and a leading `~` expanded as bash does (an earlier line of the file first, then the caller's `Lookup`; an unset variable is refused by name); any other construct (a command, `$(...)`, `${NAME:-x}`, `$1`, `~user`) is a `SyntaxError` with file and line that never quotes the line or a value; read by ng-deploy |
| `internal/vendorversion/` | the one reader and comparator of a module version (it replaced the bash lib toolbelt/lib/vendor-version.sh): `ModuleVersion` (a jar's own vendorVersion, read with `unzip -p`), `ModuleXMLVersion`, `SourceVersion` (the first `defaultModuleVersion("X")` call), `Cmp`; read by build-module, ng-deploy and check-installed-line |
| `internal/modjar/` | what the build and the deploy of a module share about the niagara_home the build writes into and about who signs its jars: `MirrorMarker` and `IsMirror` (a home made by `mirror-niagara-home.sh`; a home without the marker is refused by both tools unless `--install-into-home`), `ConfiguredAlias` (the `niagaraSigningAlias` gradle property in gradle's precedence), `Signers` and `OneSigner` (the signer of the deployed jars), `ExpectedSigner` (what the verify gate gets as `--expected-signer`, never the development signer `DevSigner` from a deployed jar) and the two warning texts each tool words its remedy after; read by build-module and ng-deploy |
| `internal/slotomaticskip/` | `Scan` and `ScanFile`: the files Slot-o-Matic skipped according to a gradle log (it replaced the bash lib toolbelt/lib/slotomatic-skip.sh), one `FAIL slotomatic-skip <path> (<reason>)` row each; read by build-module and ng-deploy |
| `internal/fstype/` | `For`: the filesystem type backing a path, from `$N4_FSTYPE_MOUNTS_FILE` or a `df -T` output the caller supplies, and `IsWindowsMount` (9p/drvfs); read by preflight and build-module (the bash lib toolbelt/lib/fs-type.sh is retired: the tests keep its answers) |
| `internal/findwalk/` | `Walk`: a tree walked as GNU find does (root followed on request, `-maxdepth`, bytewise name order), `HasDir` and `HasDirWithin` (`find -type d -name`); read by preflight, build-module and run-pure-test |
| `internal/orientguard/` + `cmd/orient-guard/` | `orient-guard <module-root>`, the BUILD-LOOP §0.a location guard of `toolbelt/orient-guard.sh`: `canon.go` resolves the path as `realpath` does (all but the last component must exist) and, for a path that cannot be resolved, as far as it exists; `guard.go` compares it with the legal prefix and prints the row; rows, messages and exit codes are in `messages.go` |
| `internal/mirrorhome/` + `cmd/mirror-niagara-home/` | `mirror-niagara-home <source_niagara_home> <mirror_dir> [exclude-jar ...]` (`toolbelt/mirror-niagara-home.sh`): the steps of `run` in order (`checkSource`, `resolve`, guard A `guardSource`, guard B `guardWipe`, `plan`, `wipe`, `build`), every refusal before `wipe`; messages, exit codes and the marker are in `messages.go` |
| `internal/puretest/` + `cmd/run-pure-test/` | `run-pure-test <module-rt-dir> <pkg.TestClass>` (`toolbelt/run-pure-test.sh`): finds JUnit and Hamcrest under `$HOME/.gradle` (`locate.go`), compiles the test with `javac` into a temporary directory and runs JUnitCore from the module dir (`run.go`); `proc.go` gives a child's status as a shell reports it; messages, exit codes and tool names are in `messages.go` |
| `internal/lint/rules/linescan/` | shared by the line-matching rules (ports of `awk_lint_each` / `awk_lint_strip_run` lints): `Code` (a file's lines with comments blanked and literal contents removed, the view a code token is matched in) and the row texts `Source` (leading space trimmed) and `Trimmed` (both ends) |
| `internal/lint/rules/golden/` | test helper: `Runner` replays a `testdata/*.txt` case set hermetically (the case's env only, exact output, the whole post-run tree), `record/record.sh` records one from the pinned bash (`record/README.md`: format and recording); `Run`/`RunMain` are Runner wrappers for the lint goldens, `Unreadable` checks the `awk_lint_run` failure contract, `BuildJar` builds the zip a `(jar)` section spells |
| `internal/bogaudit/` | `bog-audit` (`toolbelt/bog-audit.sh`): a station bog read once through `xmlsrc` and replayed through the python line scanner's state machine it replaced, `--source-dir` read as that scanner read it (`htmltext.Decode`, `javasrc.Annotations`), Python's `repr`/`str(float)`/`float()` in `pyfmt.go`; its own CLI, not an n4lint rule (one bog file plus repeatable `--module`, `CHECK<n>  <STATUS>` rows); goldens in `testdata/` (`<path> (zip)` sections are zipped as `file.xml`) |
| `cmd/bog-audit/` | `bog-audit <config.bog\|file.xml> --module <MOD>... [--source-dir <DIR>] [--strict]` |
| `internal/vendorfloor/` + `cmd/lint-vendor-floor/` | `lint-vendor-floor <rc-dir> [--strict]` (`toolbelt/lint-vendor-floor.sh`): vendored browser libraries under `<rc-dir>/vendor` parsed at the Chromium 83 floor and scanned for APIs above it. One file per concern: `apis.go` (the API table, data), `messages.go` (every printed text), `walk.go`, `tools.go` (`KIT_NODE`, `KIT_ACORN`, the toolbelt install), `classify.go` (verdicts), `command.go` (arguments, exit codes 0/1/3/4). node + acorn are external tools: `driver.js` (`go:embed`, run as `node -`) only parses and tokenizes and emits JSON lines decoded by `driver.go`. Standalone, not an `n4lint` rule: it has a SKIP row and exit 4 for a missing tool, which `lint.Run` does not model. Its node tests skip with a reason when node or acorn is missing. The ledger check `lint-vendored` (`toolbelt/lint-vendored.sh`, rule `internal/lint/rules/vendored`) is a separate `n4lint` rule: it reads `rc/vendor/VENDORED.md` and the kit's `data/vendored-defects.md` (`--defects`), no node. |
| `cmd/n4lint/` | `n4lint <rule>[,<rule>...] <args>...` or `n4lint --all [--strict] [--] <src-root>...` |
| `internal/citeparse/` | the kit citation grammar, pure: `Card` returns every evidence pointer of a card (`[ev: …]`/`[deferred: …]` clauses, per-card path aliases, prose citations) as a `Pointer` |
| `internal/citeresolve/` | one `Resolver` per pointer kind over injected `Roots` and one file cache; `Main` of `kit-cite-resolve` (status per pointer with an excerpt; a pre-filter, never a truth verdict) |
| `cmd/kit-cite-resolve/` | `kit-cite-resolve [--kit DIR] [--research DIR] [--modules DIR] [--memory DIR] [--version VER] [--format tsv\|json] [--strict] <card.md>...` |
| `internal/commissioningverify/` | `Main` of `commissioning-verify`, the §6.b commissioning punch-list of toolbelt/commissioning-verify.sh: `sourceDirs` (the `<root>/*/*-rt/src` walk), `sourceChecks` (the four source lints run through their toolbelt wrappers, the toolbelt from `COMMISSIONING_VERIFY_TOOLBELT`), `stationChecks` (bog-audit in process, CHECK11 and CHECK13-20 folded) and `owedRows` (the values-owed table reader); exit 0 clean / 1 any FAIL / 3 usage or env; goldens replayed by `golden.Runner` (`testdata/README.md`) |
| `cmd/commissioning-verify/` | `commissioning-verify <module-root> [--bog <config.bog>] [--module <MOD>] [--values-owed <file>] [--wiring-map <file>] [--strict]` |
| `internal/reportmodule/` | `Main` of `report-module`, the aggregated module conformance report of toolbelt/report-module.sh: `discover` (the artifact walk), the `perArtifact`/`perModule` member tables (`members.go`: script, suffix gate, input, row filter, verdict), run by `step` (`member_run.go`), `parseRows` (the one row parser, `rows.go`), the special members (`special.go`, `eslint.go`) and `summary`; the FAIL baseline `<module-root>/.report-baseline` (`baseline.go` reads it and groups FAIL rows NEW / BASE, `baseline_key.go` the row key, `baseline_write.go` `--write-baseline`, `baseline_messages.go` the texts); every member runs through its toolbelt wrapper (`REPORT_MODULE_TOOLBELT`); `Scripts` feeds INDEX.md's Auto column; exit 0 / 1 FAIL / 2 usage / 3 env / 4 INCOMPLETE; goldens replayed by `golden.Runner` (`testdata/README.md`) |
| `cmd/report-module/` | `report-module <module-root> [--target-version x.y] [--console-dir <dir>] [--profile hmi\|lan\|both\|unknown] [--legacy] [--wiring-map <file>] [--first-deploy] [--lint-only] [--write-baseline] [--no-baseline]` |
| `internal/scaffoldmodule/` + `cmd/scaffold-module/` | `scaffold-module <ModuleName> <out-dir> --vendor <v> [--target-version <x.y>] [--plugin-version <x.y.z>] [--type <logic\|dashboard\|driver\|library\|service>] [--with-doc] [--with-offload] [--with-sample export]` (`toolbelt/scaffold-module.sh`): copies the kit's `fixtures/<Type>` tree to `<out-dir>/<ModuleName>` with the fixture's names replaced in paths and text, adds the `templates/station-test` overlay (logic, dashboard) and `odd/VERSION-LEDGER.md` without its sample row. The kit is found from the toolbelt the wrapper was invoked from (`SCAFFOLD_MODULE_TOOLBELT`, unresolved). One file per concern: `types.go` (the `--type` table, defaults and tokens, data), `messages.go` (every printed text), `args.go`, `name.go` (the ModuleName rule), `values.go` (the option gate: `--vendor` required, the version shapes `x.y` and `x.y.z`), `subst.go` (the rules, applied in one pass), `cleanup.go` (a failed emit removes the tree this run created), `copytree.go` (the walk, built by concatenation so a symlinked toolbelt keeps its own kit; jars and wrapper scripts verbatim), `overlay.go`, `concern.go` (`add-concern` runs `<toolbelt>/module-map.sh` and returns its exit), `command.go` (step order, exit 0 / 2 usage / 3 env). VCS-free. |
| `internal/filesize/` | the size rule for this tree (`modularity-debt.txt`, `script-debt.txt`), run by `go test ./...` and by `scripts/ci-local.sh --changed`; see [filesize](#filesize) |
| `internal/cisteps/` + `cmd/ci-steps/` | the ci.yml reader of `scripts/ci-local.sh` and its `--changed` plan: `Parse` (the steps), `Select` (shellcheck, bats lints, gofmt) and `Gates` (gates.go: one table, changed file -> `go test` of the packages that read the tree, a ci.yml step replayed, or pr-size). `TestEveryCIStepAndTreeGateHasALocalTwin` fails, naming the step or package and where to add it, when a ci.yml run step or a Go test that reads the repository has no row there or a reason in `FullOnly`/`NotTreeGates`; so a new CI gate cannot miss the pre-push replay (#973, #983) |
| `internal/schemarisk/` | `Main` of `schema-risk`: the B795 §795.4 slot-diff classifier of toolbelt/schema-risk.sh. `Parse` harvests the `@NiagaraProperty`/`@NiagaraAction`/`@NiagaraTopic` slots of a snapshot (an annotation joined until its parentheses balance, `javasrc.Annotations`), `Diff` classifies each change, and the embedded `b795-795.4.csv` gives its verdict; exit 0 SAFE / 1 LOSSY / 2 OUTAGE / 3 usage / 4 env |
| `cmd/schema-risk/` | `schema-risk <before-dir> <after-dir>` |
| `internal/newretro/` | `Command` of `new-retro` (`toolbelt/new-retro.sh`): writes the retro stub, regenerates retros/INDEX.md in process through `retroindex.Generate`/`Output` (the stub is removed again when that fails) and flips retro_pending in BUILD-STATE.src.md (`Flip`, the awk it replaced); the kit root is `$KIT`, a leading `<kit-root>` holding retros/, or `NEW_RETRO_DEFAULT_ROOT`; goldens in `testdata/` recorded by `rules/golden/record/record.sh` and replayed by `golden.Runner` (the date is injected) |
| `cmd/new-retro/` | `new-retro [<kit-root>] <module\|kit> <slug> [--date YYYY-MM-DD] [--deltas N]` |
| `internal/triageconsole/` | `Main` of `triage-console` (`toolbelt/triage-console.sh`): own-module exception triage over station console logs, the awk program it replaced (`scanner`: channels C1 own frame, C2/C2b own tag or own-package path, C3 [sys] fatal, [sys.xml] drift, [sys.registry] missing own class; `--site` classes in `siteClass`), own rows in gawk for-in order (`awkorder`), awk `-v` escape processing (`escaper`); the default package, tag and module-prefix lists come from the wrapper (`TRIAGE_CONSOLE_DEFAULT_*`); goldens in `testdata/` recorded by `rules/golden/record/record.sh` and replayed by `golden.Runner` |
| `cmd/triage-console/` | `triage-console [--package PKG] [--tag TAG_LIST] [--module-prefix PFX_LIST] [--site] [--console-dir DIR] <console.txt\|dir>...` |
| `internal/kitticket/` | `Command` of `kit-ticket` (`toolbelt/kit-ticket.sh`): `gh issue create` with the ticket body, or the ticket in retros/tickets/<date>-<slug>.md when gh is absent (SKIP, exit 0) or fails (LOCAL exit 4 / FAIL exit 3); the kit root is `$KIT` or `KIT_TICKET_DEFAULT_ROOT`, and `KIT_TICKET_SCRIPT` names the script in the shell-style error messages; goldens in `testdata/` recorded by `rules/golden/record/record.sh` (fake gh in the case tree) and replayed by `golden.Runner` (date and pid injected) |
| `cmd/kit-ticket/` | `kit-ticket "<title>" [--from <retro-file>] [--repo <owner/repo>]` |
| `internal/stationsnapshot/` | `Command` of `station-snapshot` (`toolbelt/station-snapshot.sh`): copies config.bog and console*.txt as `cp -p` + `chmod 0644`, records history/** as size pointers and writes manifest.json (sha256, bytes, UTC stamp); `STATION_SNAPSHOT_SCRIPT` names the script in the shell-style error messages; goldens in `testdata/` recorded by `rules/golden/record/record.sh` and replayed by `golden.Runner` (the clock is injected) |
| `cmd/station-snapshot/` | `station-snapshot <station-dir> <out-dir>` |
| `internal/rcscan/` | `Main` of rc-scan, the browser-resource lint of a module's `rc/` assets (`toolbelt/rc-scan.sh` header: checks, flags, rows, exits): the awk port read line by line under gawk's `LC_ALL=C` rules (bytes, POSIX classes, leftmost-longest spans), each pattern pre-checked by a literal its match must hold; not an n4lint rule (its `<artifact-dir>` first, `--profile`/`--legacy` and `<check-id>: ` message contract), golden cases read with `rules/golden.Read` |
| `cmd/rc-scan/` | `rc-scan <artifact-dir> [--strict] [--profile hmi\|lan\|both\|unknown] [--legacy]` |
| `internal/obixlinkaudit/` | `Main` of `obix-link-audit` (`toolbelt/obix-link-audit.sh`): `DeclaredRows` (the selected wiring-map table), `Links` (each `display="Indirect\|Direct: <src> -> <tgt>"` of an `internal/xmlsrc` document; a malformed response is exit 3), `Report` (MATCH/MISMATCH/MISSING/SKIP rows) and the live mode's one read-only `net/http` GET (credentials from `OBIX_USER`/`OBIX_PASS` only) |
| `cmd/obix-link-audit/` | `obix-link-audit --map <wiring-map.md> (--xml <component.xml> \| --obix <base-url> --component <path>) [--table 1\|2] [--insecure]` |
| `internal/n4probe/` | `Main` of `n4-probe`: live probes of a module's HTTP API at a 4 Hz cap with one request in flight, credentials only from `--env-file` (`N4_PROBE_USER`/`N4_PROBE_PASSWORD`): `stall` (latency percentiles and histogram) and `pulse` (press, then a timeline of watched JSON fields until they return) |
| `cmd/n4-probe/` | `n4-probe stall --url <url> \| pulse --press <url> --observe <url> --field <path>... --env-file <file> [--rate HZ] [--duration D] [--insecure-tls]` |
| `internal/wiringmap/` | `Main` of `generate-wiring-map` (`toolbelt/generate-wiring-map.sh`): `Slots` (the OPERATOR and SUMMARY/READONLY `@NiagaraProperty` slots of one source, read through `javasrc.NiagaraProperties`), the bare-key lexicon display names and the three-section render whose tables `internal/obixlinkaudit` reads back; `testdata/*.txt` are golden runs recorded from the bash script by `rules/golden/record/record.sh` and replayed by `golden.Runner` in the case tree as cwd (`CHDIR=1`) |
| `cmd/generate-wiring-map/` | `generate-wiring-map <facade-src-dir> [--lexicon <module.lexicon>] [--output <file>]` |
| `internal/storedrepack/` | `Main` of `stored-repack` (`toolbelt/stored-repack.sh`): the entries of a jar streamed through `archive/zip` into a temporary file beside the output, every one STORED with its sizes in the local header, in signed-jar order (manifest, each `META-INF/<ALIAS>.SF` with its blocks, then the rest in input order), checked and linked into place; `jarlist/` (test side) lists an output jar, and the input jars are `golden.BuildJar` specs; `testdata/*.txt` are golden runs recorded from the bash script with the `testdata/setup.sh` hooks, compared through that listing |
| `cmd/stored-repack/` | `stored-repack <in.jar> <out.jar>` |
| `internal/niagaratest/` | `Main` of `run-niagara-test` (`toolbelt/run-niagara-test.sh`, kit spec C40, Go tool G33): `Verdict` reads a test run log line by line (`bufio.Scanner`, lines capped at `MaxLine`) and passes it only when every `Total tests run: N` summary has N > 0 and 0 failures and no line reports a stray failure count, `invalid test target(s)` or `failed signature validation`; the exit code and BUILD SUCCESSFUL are never read; `TestNG` (`verdict --testng <testng-results.xml> [<log>]`) streams the results file of `test.exe -output:<dir>`, the authoritative record (its summaries go to stderr; `encoding/xml` decoder, file capped at `MaxTestNGBytes`, 64 MiB), and passes it only when total > 0, failed = skipped = 0, no test-method (config included) has status FAIL and the root counts match the test-methods; exit 0 PASS / 1 FAIL / 2 usage / 3 unreadable log; `run` copies the install under `%TEMP%` (robocopy), builds `:<part>:jar :<part>:moduleTestJar` against the copy, runs `bin\test.exe -output:` and judges with `verdict --testng`, every process behind the `Runner` seam (`execRunner` kills a timed-out process group); it refuses an install under a user home or used by a running station (a service's unreadable `station.exe` attributed through its `niagarad` service, else refused), never writes the install (snapshot compare), fails when the NRE writes a real `%USERPROFILE%\Niagara4.*` registry or security dir or leaves no `etc`/`security` in the scratch user home (passed to test.exe through `WSLENV niagara_user_home/w`), builds with a WSL `--jdk8` and the caller's `--gradle-user-home`, with `--module-verification low` (test only, off by default) appends `niagara.moduleVerificationMode=low` to the copy's `defaults/system.properties` only (refused when it resolves into `--install` or out of the scratch dir; the install's file is sha256-checked before and after), with `--exclude-jar <glob>` (repeatable, a case-insensitive jar basename of `*` `?`) leaves the matching top-level `modules\*.jar` out of the copy (a glob matching no jar is FAIL, exit 2, before any copy), fails when the build changes the `--gradle-root` git worktree (`git status --porcelain=v1 -z --untracked-files=all` plus a sha256 per listed file, before the copy and after cleanup; a root that is no git worktree is exit 3 before any copy), with `--restore-gradle-root` checks out only the files that were clean before and the build modified (`--literal-pathspecs`, never a dirty or untracked file, the run stays FAIL), on a failed run (exit 1/3/4) keeps a redacted run log (`diagnostics.go`, with its bounds in `diagdata.go`, its line ring in `linering.go`, its evidence in `runevidence.go` and its redaction in `redact.go`: the runner's rows, the last 200 stderr and 50 stdout lines of test.exe through a line ring cut at 4 KiB a line, the `-output:` listing, the exit status; `<UTC timestamp>-<module>.log`, 0600, under `--log-dir`, default `$XDG_STATE_HOME/run-niagara-test`; scratch, copy and home paths become `<scratch>`/`<copy>`/`<you>`, install paths stay), kills only its own Windows processes by PID and deletes only the dir it created; exit 0 PASS / 1 FAIL / 2 usage or refused / 3 environment / 4 timeout; hand-written CLI goldens replayed by `golden.Runner` (`testdata/README.md`), the orchestration tested on a fake runner, a live run opt-in (`RUN_NIAGARA_TEST_LIVE=1`) |
| `internal/retrodeltas/` | `Main` of `count-retro-deltas` (`toolbelt/count-retro-deltas.sh`, G39): per retro, the rows of its delta section vs its `**Delta count**`, `<!-- deltas: N -->` header and generated `retros/INDEX.md` Deltas cell; `OK`/`MISMATCH` rows and a TOTAL line; exit 0/1/3 |
| `cmd/count-retro-deltas/` | `count-retro-deltas <retro.md>...` |
| `internal/retrorows/` | the delta rows of a retro whatever its column layout (`Parse`: id normalised to `Δ<id>`, text, target, evidence, a trailing `#N` as the tracking issue, an APPLIED-style status), `Area` (mcp-n4 / build-n4-module from explicit names, then kit words), `Summary`, `AppendIssue` (writes ` #N` onto a kit row) |
| `internal/clientdenylist/` | the private client denylist read as the client guard reads it (one RE2 pattern per line, case-insensitive); `Match` returns rule numbers only, never the matched text |
| `internal/retrogh/` | the GitHub side of retro deltas through an injectable `Runner`: `Marker`, `ListLabeled` / `Markers` (body and comments), `Search`, `Create`, `Comment`, `EnsureLabels`, `State` |
| `internal/retrodup/` | `Tokens` / `Score` / `Terms`: weighted-token Dice score that says whether two delta descriptions are the same change (identifiers weigh 3, words 1) |
| `internal/retroissues/` | `Command` of `retro-issues` (`toolbelt/retro-issues.sh`, CONTRIBUTING.md § 6.3): retro deltas to GitHub issues, dry run by default, scrubbed, deduplicated by marker and by meaning; `--check` lists the open ones |
| `cmd/retro-issues/` | `retro-issues [--apply [--write-back]] [--area A] [--alias <stem>=<ALIAS>]... [--only ids]... [--new ids]... [--dup-threshold F] <retro.md>...` or `retro-issues --check` |
| `internal/ledgercheck/` | `Main` of `ledger-check` (`toolbelt/ledger-check.sh`): a client's `VERSION-LEDGER.md` against the kit's `templates/VERSION-LEDGER.md` (title, sections, Versions header, Status vocabulary, dates, declared classes, defects with a class, the template's sample row); rows `FAIL|WARN  ledger-check  <file>[:<line>]  LC<n>: ...`; exit 0/1/3 |
| `cmd/ledger-check/` | `ledger-check [--template <VERSION-LEDGER template>] <VERSION-LEDGER.md>` (the wrapper sets `LEDGER_CHECK_TEMPLATE`) |
| `cmd/run-niagara-test/` | `run-niagara-test verdict [--testng <testng-results.xml>] [<log>\|-]`; `run-niagara-test run --install <dir> --gradle-root <dir> --part <part> --module <module> [--timeout <dur>] [--keep-home] [--scratch <dir>] [--jdk8 <dir>] [--gradle-user-home <dir>] [--module-verification low] [--exclude-jar <glob>]... [--restore-gradle-root] [--log-dir <dir>]` |
| `internal/prepush/` | `Run(args, stdin, stdio)` of `pre-push` (`.githooks/pre-push`, a launcher): the client-identifier guard on the whole stdin, then every ref line through the live-doctrine citation gate, the changelog gate (`changelog.Main`, in process) and the retro gate with its content half, in the bash hook's order with its messages and exits. One file per concern: `refs.go` (the ref lines), `range.go` (the pushed range), `git.go` (the gate's git questions over `gitcmd.Command` with no directory: `git <args>` in the hook's directory, no `-C`, which the fake git of the hook tests needs), `clientguard.go`, `livecite.go`, `retro.go` + `classify.go`, `sweep.go`, `gate.go` and `run.go` (composition), `paths.go` (every path class, trailer and tool location, data) and `messages.go` (every line it prints). The pushed tree's own `kit-cite-resolve.sh`, `kit-state.sh` and `sweep-build-state.sh` are executed from `<toplevel>/build-n4-module-kit/toolbelt/`; any git failure, unreadable input or missing tool refuses. Tests drive `Run` against throwaway repositories with only git, bash and cat on PATH |
| `cmd/pre-push/` | `pre-push <remote> <url>`, ref lines on stdin (the git pre-push contract); exit 0 lets the push go on |
| `internal/installtools/` | shared by the install and bootstrap commands of `scripts/`: `Launcher` (the invoked `scripts/<tool>.sh`, from `INSTALL_TOOLS_LAUNCHER`; its directory names the repository and its header comment is the usage text, read when asked), `SHA256` and `SameContent`, `Copy` (`cp`: an existing target rewritten in place) and `AddExec` (`chmod +x` under the umask), `IsFile` / `IsDir` / `Exists` (the shell file tests with an error for "could not look"), `GitConfig` (a key's value read from `git config -z --list`, so an unreadable configuration is an error and never "unset") and `GitStatus` (git's own exit status over `gitcmd.Command`, for the commands whose failure ended a `set -e` installer with it; 127 for a git that gave no exit code) |
| `internal/skillinstall/` | `Main` of `install-skill` and `DriftMain` of `check-skill-drift`: `layout.go` (names and paths), `table.go` (the `SKILLS="<name>:<path> ..."` line read from `scripts/install-skill.sh`, the one place that names the skills), `options.go`, `install.go` + `materialize.go` (copy on a sha256 difference, `--dry-run`, `--force`, then `bash <kit>/toolbelt/kit-state.sh --write <kit>`), `drift.go` (one PASS or FAIL row, never a write); exit 0 / 1 diverged / 2 usage / 3 environment |
| `cmd/install-skill/`, `cmd/check-skill-drift/` | `install-skill [--skill <name>] [--home <dir>] [--dry-run] [--force]`; `check-skill-drift [--skill <name>] [--home <dir>]` (both through their `scripts/*.sh` launcher, which also keeps the up-front sha256 tool check) |
| `internal/kitresolve/` + `cmd/kit-resolve/` | `kit-resolve [--refresh] [--offline-ok]` (`scripts/kit-resolve.sh`): `candidate.go` (`$BUILD_N4_KIT`, the kit-main worktree, the default checkout; a candidate that cannot be examined is refused, never skipped), `repo.go` (fetch, dirty paths, ahead/behind of `origin/main`, the kit-main fast-forward) and `command.go` (the rules in header order); stdout is the one `KIT=<path> SHA=<sha> (<fresh>, clean)` line; exit 0 / 2 refused / 3 usage or no candidate |
| `internal/hookinstall/` + `cmd/install-hooks/`, `cmd/install-client-hooks/` | `Main` of `install-hooks [--force] [--uninstall]` (`repohooks.go`: the local `core.hooksPath` of the working directory's repository, then one run of `.githooks/post-merge`, `postmerge.go`) and `ClientMain` of `install-client-hooks [--force] <client-repo>` (`clienthooks.go`: the pre-push template copied into the client clone, `core.hooksPath` and `n4kit.toolbelt` set locally; `activehooks.go`: the default hooks directory scan that refuses to silence an active hook) |
| `internal/labsim/` + `cmd/lab-sim/` | `lab-sim run\|check\|get\|set\|status\|stop\|probe\|bacnet-probe`, a field-device simulator for the laboratory (Modbus TCP and BACnet/IP, the latter not validated against another stack; `internal/labsim/README.md` has the scenario format and the commands). One package per concern: `modbus` (the wire codec: MBAP frame, PDUs, exceptions, limits), `model` (devices and points free of any protocol, with behaviours and faults), `regmap` (the four tables, encodings and byte orders), `scenario` (the JSON file, its defaults, one message per fault, `Build`), `bacnet`, `bacobj` and `bacserver` (the BACnet codec, the object model with its property tables as data, and the UDP server of one device, with bounded tables and a per-source rate), `mbserver` (bounded connections, a read deadline per frame, an injected clock and sleep), `reqlog` (one JSON line per request), `control` (the control port, server and client) and `loopback` (the one check behind every refusal of a non-loopback address); the root package only composes them (`run.go` serves a list of front ends, where another protocol is added) and holds every printed text in `messages.go` and `usage.txt`. Tests go through real loopback TCP and UDP on port 0 and never sleep for a behaviour: time is the injected clock |

The engine walks each root once and reads and scans each file once for every selected rule. Every row is
`<WARN|FAIL|PASS|ADVISORY>  <check>  <path>:<line>  <message>`, or `<WARN|FAIL|PASS|ADVISORY>  <check>  <path>: <message>` for a
file-level finding (`Line` 0). With `--all` or a rule list, rules run in registry or requested order and each
rule's rows stay contiguous.

### Preview a guide card at 120 characters

From `go/`, pipe one Markdown card through `card-reflow` and review the diff:

```sh
card=../build-n4-module-kit/types/logic.md
go run ./cmd/card-reflow < "$card" | diff -u "$card" -
```

A diff exits 1 when it finds changes. The tool reads stdin and writes stdout only. Never redirect output
to the input file: the shell would truncate it. Use `-h` or `--help` for usage (exit 2 for invalid arguments,
3 for I/O errors).

The filter wraps prose and simple list items at single spaces, without joining lines or splitting code spans,
links or evidence tags. It preserves hard breaks and skips headings, tables, code blocks and ambiguous markup.
Like `internal/cardwidth`, it leaves a final token that alone crosses the limit. This is a preview, not a full
Markdown parser: review remaining long lines by hand. It never updates `internal/cardwidth/baseline.txt`.

### filesize

The debt-list model of research-sdd, for production Go files under `go/`:

- Counted: not a test, not under `testdata/` or `bin/`, not under a path the go tool ignores, not generated
  (a `// Code generated ... DO NOT EDIT.` line before the `package` clause).
- Run: `go test ./...`, and `scripts/ci-local.sh --changed` (so also the pre-push hook)
  for a change touching a `.go` file.
- `SoftLimit` (200 lines): a file over it needs a line in `modularity-debt.txt`:
  `<path under go/> <lines> <legacy|accepted> <reason of at least 10 characters>`, sorted by path (`LC_ALL=C`).
- 400 or less (`HardLimit`): a ceiling. The file may shrink freely and grow up to 400,
  with its line raised in the same change.
- Over 400: the count is exact. It may not grow, and when it shrinks its line is lowered.
  Nothing new is admitted above 400: an `accepted` line is never above 400.
- `legacy` lines are the files recorded when the list was created (#969) and are never added.
  A new file over 200 lines is `accepted`, with a reason.
- A listed file at 200 lines or less must have its line deleted.
- An unlisted file over 200 fails with the line to add (`<path> <n> accepted <reason>`).
  Every message names the exact line to add, raise, lower or delete, and says to split the file by responsibility.
- There is no WARN band: a warning for an unlisted file would be a failure under another name.
- Run it: `cd go && go test -count=1 ./internal/filesize`.
- After shrinking files, run:
  `NT_FILESIZE_UPDATE=1 go test -count=1 -run TestTheGoTreeKeepsItsFilesSmall ./internal/filesize`.
  It lowers counts and deletes the line of a file that is gone or at 200 lines or less.
  It never raises a count or adds a line. When a file moved, change its path by hand first.
- Known limit: the test sees only the tree, so a diff that adds a `legacy` line or raises one above 400 is for the
  reviewer to refuse.
- Shell and JavaScript tools (#1502): the same rule, limits and line format for `*.sh` and `*.js` under
  `build-n4-module-kit/toolbelt/` and `scripts/`, with paths from the repository root, in `script-debt.txt`
  (`TestTheScriptTreeKeepsItsFilesSmall`; update with `NT_FILESIZE_UPDATE=1` and that test name). The files listed
  there were recorded when the list was created and are `legacy`. `tests/*.bats` and the two long guides have no
  gate: `go test -v -run TestTheScriptTreeKeepsItsFilesSmall ./internal/filesize` logs their counts. `ci-local.sh
  --changed` does not yet run this gate for a shell-only change (CI's Go job does).
- Split by responsibility (data apart from logic), behaviour unchanged, never only to get under the number:
  a file of 207 lines that sheds 28 lines into a file that belongs with it
  spreads related code without improving the design.

## Check a staged help directory

From `go/`, run `go run ./cmd/doc-html-shape /path/to/src/doc` on the generated tree, or point it at the
staged `doc` directory after `docCopy`. Check the staged copy when the build transforms or excludes files.

- Supply one directory with `toc.xml` and at least one `.html` or `.htm` page. Use regular files only.
- The check matches decoded local `tocitem` targets to files, not fragments or query parameters. External
  targets get a warning, never a network request. It does not infer help coverage from the palette.
- It checks HTML bytes for UTF-8 and looks for `<head>`, `<body>` and `</body>` at the start of a line
  after optional indentation. This is a layout check, not a browser parser or a Gradle configuration check.
- The built command exits 0 for a clean tree, 1 for findings, 2 for usage or 3 for incomplete checks
  (including malformed TOC, nonregular entries or an HTML/TOC file over 4 MiB). `go run` wraps nonzero exits.

## Check a widget for serial lookups

From `go/`, build the optional `widget-serial-resolve` command and pass the JavaScript source root:

```sh
go build -o ./bin/widget-serial-resolve ./cmd/widget-serial-resolve
./bin/widget-serial-resolve path/to/ModuleA-ux/src/rc
```

A warning means the next iteration waits for the previous point. If the points are independent, consider
`baja.BatchResolve`. Keep an ordered loop if a later step needs an earlier result. The check does not run
JavaScript or infer dependencies. It is separate from `n4lint --all` and `report-module`.

The scanner recognizes files starting with an anonymous AMD `define` with literal dependencies `baja!` and
`bajaux/Widget` bound to `baja` and `Widget`. In a class extending `Widget`, it looks for a direct braced
`for (const ord of ords)` in an async method, with `await baja.Ord.make(ord).resolve()` as a statement or a
`const` initializer. The loop variable can have any name. Aliases, nested blocks, callbacks and calls with
resolve options are outside the check. It skips ambiguous `baja` references rather than inferring types.
Minified `*.min.js` files and `build`, `node_modules`, `vendor` and `dist` directories are excluded.

Warnings exit 0 by default or 1 with `--strict`. Usage and environment errors exit 3. Use `--help` for syntax.

## Find help passages to review

Run `doc-note-audit <guide-dir> <help-dir>` offline from `go/`. Point it at one local version's extracted help text,
not a mixed tree of source, course notes and help. For example:

```sh
go run ./cmd/doc-note-audit ../build-n4-module-kit/types /path/to/devguide-clean
go run ./cmd/doc-note-audit ../build-n4-module-kit/types /path/to/bajadoc-clean
```

Open each `REVIEW` location and compare the passage with the **specific claim**. For example,
`REVIEW actions.md:39 doX buildingComplexes.txt:107` would point from a guide note to a possible help passage
(paths relative to their respective roots). A symbol alone cannot establish what the passage says.

- In regular `.md` files, the command looks for “Not documented by Tridium” across wrapped lines. It takes up to
  four distinct backticked symbols from the following text in that paragraph or bullet, falling back to preceding
  text for a trailing note. Calls, annotations and qualified names contribute the final identifier (at least three
  ASCII word characters), not arguments or qualifiers. This is a heuristic, not a Markdown parser.
- Each regular `.txt` file is read once. A row shows the first three matching lines per symbol at most (case-sensitive,
  whole ASCII words). `NO_HIT` means only that the literal didn't match; `UNSEARCHABLE` means no usable symbol.
  Review both manually too: different wording or formatting can hide relevant passages.
- The binary exits 0 for a completed search, 2 for usage and 3 for input errors (including no notes or no nonblank
  help text). Both trees are read recursively as UTF-8 without NULs; symlink entries are skipped.

## Check palette entries against staged help

From `go/`, pass the owning module name, its generated XML palette and the directory containing the help files:

```sh
go build -o ./bin/help-page-missing ./cmd/help-page-missing
./bin/help-page-missing demo path/to/demo-rt/module.palette path/to/demo-doc/src/doc
```

For `demo:Fan`, the exact filename is `demo-Fan.html`. If `help.guide.base` redirects the guide to another
module, pass that destination directory instead. The command does not read lexicons, follow a TOC or query a
station. A warning only means the file was absent from the directory checked. It does not test page contents,
Workbench navigation or view types not listed in the palette.

This optional check accepts a regular XML palette up to 4 MiB. Use `m="d=demo"` before or on the first
`t="d:Fan"`. Names use ASCII letters, digits and underscores and cannot start with a digit. Repeating an
identical mapping is fine. The check visits direct `p` entries under `bajaObjectGraph` and nested `baja:Folder`
or `baja:UnrestrictedFolder` containers, not properties inside an entry. It reports each distinct type once,
at its first line. Types owned by other modules are counted separately and not checked.

Exit 0 means all checked filenames exist as regular files, 1 means missing pages, 2 means bad arguments and
3 means the check was incomplete (including unknown aliases, no matching entries or a nonregular page).

## Adding a lint rule

1. Create `internal/lint/rules/<name>/` with a type that implements `lint.Rule` (`ID`, `Severity`,
   `Check(*javasrc.File) ([]lint.Finding, error)`), plus `Spec() lint.Spec` carrying the parse mode,
   usage line and file selection of the bash lint it replaces. `Check` sets `Line` and `Msg`, and
   `Severity` only on a finding that differs from the rule's `Severity()` (a rule that emits WARN and
   FAIL rows); the engine fills an unset one. Return a non-nil error only when the file cannot be
   analyzed (e.g. unbalanced braces): the engine prints `<lint>: cannot scan <path>: <rule-id>: <error>`
   on stderr and exits 3, as for an unreadable file. Never drop a file silently.
   Row columns: `Finding.Check` is the sub-check shown in the check column (empty shows the rule ID), so
   one rule can report several named checks. `Line` 0 is a file-level finding printed as `<path>: <msg>`;
   rows with `Line` ≥ 1 are unchanged. `Spec.BarePathRow` prints a `Line` 0 finding as `<path>  <msg>`
   instead (two spaces, no colon), the row of lint-structure. The runner fills `Finding.Path` only when the
   rule leaves it empty, so a per-file rule may set it to any subject: with `BarePathRow` a row such as
   `WARN  lint-status-parity  <Class>  N=…` needs no new field (the lint-status-parity port, branch r10/status-parity-go). Severity `Pass` prints `PASS` and never affects the exit code.
   `Spec.UsageExit` is the exit code of a usage error when the rule runs alone (0 means 3).
   A directory the walk cannot read prints `<lint>: cannot list every file under <root>: find: '<dir>': <reason>`
   (`<dir>` quoted as GNU find does under `LC_ALL=C`: `\'`, `\\`, `\n`-style C escapes, 3-digit octal for
   other control bytes and bytes from 0x80) and, by default, stops the rule: no rows, no later root, exit 3,
   as `scan_files_or_exit` does. Set `Spec.ContinueOnWalkError` only when the bash lint used `awk_lint_run`,
   which scans the files it did list (env line, rows, next root, exit 3), and write that reason in a comment
   beside it (reference: `rules/nullcontext`).
   Severity `Advisory` prints `ADVISORY` and, like `Pass`, never affects the exit code, `--strict` and
   `--all` included: a note that must not turn into a failure.
   Severity `Info` prints `INFO` and never affects the exit code either (lint-servlet's information rows).
   `Spec.StrictFails` prints the rule's WARN rows as FAIL under `--strict`, for a bash lint that rewrote its
   severity column (`v = strict ? "FAIL" : "WARN"`); the exit code is 1 either way. `Spec.RelPaths` prints a
   per-file rule's row path as `${file#"$root/"}` (relative to the root; a root given with a trailing `/`
   keeps the whole path, as the expansion does). `Mode` `Trailing` parses `<root> [--strict]...`: the first
   argument is the root as given, every later one must be `--strict`, and anything else prints
   `<lint>: unknown option: <arg>` (exit 3) before the root is checked (reference: `rules/servlet`).
   `Mode` `Valued` parses `[<option> <value>]... <root>` for a lint with one value option (`Spec.Option`,
   e.g. `--wiring-map`): the option and the root in any order, the last value wins, and a missing value, any
   other `-` argument or a second root prints the usage line alone. The rule reads the value by implementing
   `lint.Configurer`: run alone, it gets the parsed `Args` after the root check and before the walk and
   returns a new rule value of its kind holding what it read, which runs instead (never mutate the
   registered rule: a later run in the same process, or a rule list, would see the values); a non-nil error
   is printed verbatim on stderr and exits 3 (reference: `rules/linktargetflags`). Repeatable
   value options go in `Spec.Options` (every value, in order, in `Args.Values[<option>]`) and `--strict` is a
   flag only with `Spec.ValuedStrict` (reference: `rules/inlinesiteliteral`). Boolean flags go in `Spec.Flags`
   (e.g. `--no-default-allow`): anywhere, no value, `Args.Flags[<flag>]` true when given; `<flag>=<v>` is an
   unknown option (reference: `rules/privateapiimport`).
   `Mode` `Anywhere` takes `--strict` before or after the root; another `-` argument prints
   `<lint>: unknown option: <arg>` and a second root `<lint>: unexpected argument: <arg>` (exit 3, no usage
   line), and no root the usage line (reference: `rules/wbthreading`). `Spec.CheckFirst` prints a finding as
   `<check>  <SEV>  <path>:<line>  <msg>` (the check before the severity), the row lint-wb-threading always
   printed; the empty-root ERROR row keeps the standard shape.
   `Mode` `FileFirst` parses `[--strict] <file> <root>...` for a lint whose first operand is a file (only a
   first `--strict` is a flag; the file must be a regular file, its error `<lint>: <Spec.Option> not found:
   <file>` printed before any root is checked; every later operand is a root). `Spec.Option` is the file's
   noun here, read by the same `ParseValued`/`ValueOptions.Option` as a `Valued` option; the rule reads the
   file (`Args.Option`) in `Configure`; `n4lint --all` leaves it out and a rule list refuses it. `Spec.Joined` gives
   a `TreeRule` the files of every root in one `CheckTree` call after the last root, and a finding with
   `Line` 0 and no `Path` prints `<SEV>  <check>  <msg>`; severity `Summary` prints `SUMMARY` and never
   affects the exit code (reference: `rules/manuallabels`, one UI haystack and one total over its roots).
   An empty root is an error, never a clean pass, for every rule (the K20 guard of
   `lint-silent-protection.sh`, made the engine default after the 2026-10-22 truth audit): a root where
   the rule selects no file prints `ERROR  <check>  <root>  <msg>` on stdout and stops the rule like a walk
   error (no later root, exit 3). `Spec.EmptyError` (`lint.EmptyRow{Check, Msg}`) only shapes that row:
   `<check>` is `Check`, or the rule ID when empty; `<msg>` is `Msg`, or by default
   `no <pattern>[ or <pattern>...] sources found (wrong path or empty source tree)` from `Select.Names`.
   The one opt-out is `Spec.EmptyOK`, for a lint whose own contract makes an empty root clean (reference:
   `rules/lexiconascii`, LA5: a module with no `*.lexicon` has nothing to check): no ERROR row, exit 0.
   `Spec.OptionalInAll` applies that opt-out under `n4lint --all` only, for a rule whose files belong to one
   profile (`rules/spapoll` reads a -ux root's `*.html`/`*.js`; `--all` also runs on -rt roots without them);
   run by name or in a rule list the rule keeps the ERROR row.
   It is decided per root after the walk, so a walk error wins and prints no ERROR row. `Spec.BareUsage` prints only the usage line on an unknown flag
   (`-h` included), for a bash lint whose `-*)` case printed the usage alone; the exit stays `UsageExit`.
   `Spec.IntFlags` (with `Spec.Configure`) takes a bash lint's own numeric options (`--max-class <n>`, its
   `AL_FLAG_HOOK`) among the leading flags and builds the rule from their values; a bad value prints
   `<lint>: <flag> needs a non-negative integer` and the usage line (exit 3).
   `Spec.ShortScanError` words an unreadable file as `awk_lint_each` did (`<lint>: cannot scan <path>: <reason>`)
   instead of `awk_lint_run`'s awk error (reference: `rules/agentonshape`).
   Every engine feature lands as one `Spec` field (or severity) plus a doc and a table test; a rule opts
   in by setting it, never by a private copy.
   A lint whose report is ordered by check rather than by file implements `lint.TreeRule` instead
   (reference port: `rules/timers`, lint-timers, which also keeps gawk's matching and `for (k in a)` order;
   that order lives in `rules/awkorder`, which the per-file `rules/configsanity` uses too):
   `CheckTree(files []*javasrc.File)` gets every selected file under the root in walk order, and sets
   `Path` on each finding; a non-nil error prints the findings returned with it, then `<lint>: <error>`
   (the rule writes the whole text) and exits 3. A spec sets exactly one of `Rule` and `Tree`, and its
   value implements only that interface (`Command` panics otherwise). A `TreeRule` whose selected files hold
   nothing it checks (reference: `rules/duplicatehelper`, no `-rt`/`-ux`/`-wb` `src/` file under the root)
   returns `lint.ErrEmptyRoot`: the `Spec.EmptyError` row, the rule stops and the exit is 3:

   ```go
   type rule struct{}

   func (rule) ID() string              { return "lint-x" }
   func (rule) Severity() lint.Severity { return lint.Fail }
   func (rule) CheckTree(files []*javasrc.File) ([]lint.Finding, error) {
   	var out []lint.Finding
   	for _, f := range files { // first check, every file
   		out = append(out, lint.Finding{Check: "first", Severity: lint.Pass, Path: f.Path, Msg: "ok"})
   	}
   	return out, nil // then the next check over every file, and so on
   }

   func Spec() lint.Spec {
   	return lint.Spec{Tree: rule{}, Mode: lint.One, Usage: "usage: lint-x.sh <src-root>", UsageExit: 2,
   		Select: lint.Selection{Names: []string{"*.java"}}}
   }
   ```
   A lint that checks a module's layout rather than its sources (directories, files above or beside the
   root) implements `lint.RootRule` (`CheckRoot(root string)`; reference port: `rules/structure`) and sets
   `Spec.Root`: the runner walks nothing for it, so `Select` and `ContinueOnWalkError` do not
   apply; a root with nothing it checks returns `lint.ErrEmptyRoot`, which prints the `Spec.EmptyError` row
   (`Msg` required) and exits 3 like any empty root; it reads files itself and returns a non-nil error, which
   fails closed like a `TreeRule` error, for anything it cannot read. `n4lint --all` (source roots) leaves it
   out; it runs by name or in a rule list.
   `Spec.ValuedNamed` gives Mode `Valued` lint-write-path's named errors instead of the usage line alone
   (`<lint>: unknown option: <arg>`, `<lint>: <option> requires a file argument`, `<lint>: unexpected
   argument: <arg>`, all exit 3) and lets an empty argument leave the root unset; with `Spec.Options` and
   `ValuedStrict` it parses `<root>` with `--strict` and several value options anywhere, and the rule reads
   the last value of each (`Args.Values`) through `lint.Configurer` (reference port: `rules/writepath`). A `TreeRule`
   or `RootRule` error that is a `*lint.RowError` prints its `Row` on stdout (after the findings returned
   with it) instead of `<lint>: <error>` on stderr, still exit 3, for a bash lint whose env errors were
   stdout rows. `Finding.Status` prints another first column (`STALE`, `DRIFT`) for a row that counts as
   its `Severity`.
   A rule of another kind whose roots are module roots, not source roots (reference: `rules/duplicatehelper`),
   sets `Spec.ModuleRoot`: `n4lint --all` leaves it out too.
2. Add the `Spec()` call to `rules.All()`.
3. Write the tests first and watch them fail: record every bats run of the old script as a golden case
   (point the suite's lint variable at a wrapper that runs the old script and writes args, exit, stdout,
   stderr and the tree in the `golden` format; reference: `rules/setnullord`), add edge trees, and call
   `golden.Run(t, Spec(), <min cases>)`. The format is in the `rules/golden` package comment (a
   `-- <path> (noeol) --` section is a file whose last line has no newline). A port of an `awk_lint_run`
   lint also calls `golden.Unreadable(t, Spec(), <src>)` for its walk-error contract. Recorded rows catch
   what hand-written expectations miss (row order, gawk hash order, read and grep quirks); a port whose
   tests restate the bats assertions as substrings, or that copies the golden parser into its own
   package, is a review finding. `[ev: retro go-lint-timers Δ1]` `[ev: retro go-lint-ord-ports Δ2]`
   A port that is not a lint rule (a command with env, side effects, modes or symlinks) replays its cases
   through `golden.Runner` and records them with `rules/golden/record/record.sh` from the pinned bash
   (`rules/golden/record/README.md`); it keeps no golden loop or recorder of its own.
   A new rule with no bash lint behind it (reference: `rules/machinedefaultpath`) writes its golden cases by
   hand from the doctrine (usage, empty root, pruned directories, several roots) and its table tests from the
   doctrine's positive and negative shapes, RED first.
   A command that writes files records each one as an `@after <file>` section of its case, and runs
   every case with the case tree as its working directory (`CHDIR=1` in `record.env`), so relative
   `--output` paths replay too (reference: `internal/wiringmap`). `[ev: retro r10-generate-wiring-map-go Δ1]`
   A command whose output is a binary archive pins its observable contract, not its bytes: the case's
   `setup.sh` builds each input from a text spec, and the run goes through a wrapper that writes a listing
   of the output (entry names, order, method, size, content hash) that the Go replay writes too
   (reference: `internal/storedrepack`, `testdata/setup.sh`). `[ev: retro r10-stored-repack-go Δ1]`
   Budget a port's tests against the code it replaces: reuse `golden.Runner` (its `Setup` hook, one shared
   listing) before adding a test-only package, keep a unit test only for what no golden can see, and prove a
   slimming with the same mutation table before and after. `[ev: retro r10-stored-repack-go Δ3]`
4. Make `toolbelt/lint-<name>.sh` a wrapper like `lint-null-context-write.sh`: keep its header (description,
   Usage, Exit, `# Mutation:` lines) and exec `n4lint <rule-id> "$@"` via `go_tool_bin`.
5. Prove the old and new scripts print the same bytes on the bats fixtures and real trees; list every
   intended difference in the PR.
6. Fix the bash lint's truth bugs only after the byte-identical port, one commit each, RED first: a
   hand-written `testdata/truth-*.txt` case (same format) plus a bats test whose `# Mutation:` pin names it.
   A line-matching rule reads `linescan.Code(f)` (or `f.Stripped()` when the token lives in a literal),
   never the raw line cut at its first `//` (string-unaware: a `//` in "http://h" hid the rest of the line).
   An annotation harvest calls `javasrc.Annotations` and never counts parentheses itself; it reads the
   name and flags from the annotation's `Code` (`Text`, which `NiagaraProperties` hands over, keeps the comments of
   raw lines: give it `f.Stripped()`): on raw lines a `(` in a javadoc or a string literal held the scan
   open and dropped every
   annotation after it, and a flag word in a comment changed the table. `[ev: retro r10-generate-wiring-map-go Δ3]`

Do not copy the walker, the formatter, the argument parser or the comment stripper into a rule package;
change the shared code instead.
A tool that writes a file another tool reads (generate-wiring-map writes the map obix-link-audit reads)
tests its output through the reader's parser (`wiringmap.TestMapReadBack` calls `obixlinkaudit.DeclaredRows`),
and the reader finds a column by its header cell, never by a fixed index: a column added to the generator
shifted the audited RT slot onto the display name. `[ev: retro r10-generate-wiring-map-go Δ2]`
A STORED zip entry written from Go goes through `zip.Writer.CreateRaw` with the CRC and size of the source
header and the bytes streamed from `zip.File.Open`, which fails at EOF when they do not match: `CreateHeader`
always sets the data-descriptor flag, and `java.util.zip.ZipInputStream` rejects a STORED entry that has one.
`[ev: retro r10-stored-repack-go Δ2]`

## Review widget listeners and saves

From `go/`, choose one optional check and supply the JavaScript source root:

```sh
go build -o ./bin/widget-checks ./cmd/widget-checks
./bin/widget-checks bajaux-destroy-leak path/to/demo-ux/src/rc
./bin/widget-checks widget-save-without-modified --strict path/to/demo-ux/src/rc
```

- `bajaux-destroy-leak` looks for direct `window` or `document` calls in `doInitialize` such as
  `window.addEventListener('resize', this.resize)`. Check teardown if the same class has no matching
  two-argument removal with that receiver, literal event and handler. A match does not prove it runs.
  Local DOM handlers, subscriptions, aliases and registrations with options are outside this check.
- `widget-save-without-modified` asks whether a direct `this.save()` statement (including `return` or
  `await`) needs a dirty check. It skips `save` and `doSave`, and suppresses the hint after any earlier
  `this.isModified()` in the method, even in a condition. A caller can deliberately save clean values.

Both checks look for direct statements in classes extending `Widget` inside an anonymous AMD factory
with a literal `bajaux/Widget` dependency bound to `Widget`. They use tokens, not type or control flow
analysis. Review shadowed names and cleanup in helpers manually. Neither check runs in `n4lint --all`.
Warnings exit 0 by default, 1 with `--strict`. Usage and environment errors exit 3.

## XML rules

R8-D12: an XML or `.bog` lint is ported only onto `internal/xmlsrc`, never onto its own regexes or a second
tokenizer. Each file is read once (UTF-8, ISO-8859-1 or US-ASCII; a zipped `.bog` unzipped in memory) and is either
a well-formed `Doc` or an `*Error` printed as `path:line:col: message`; a malformed file is a finding, never an empty
result. One exception follows Niagara: a `bajaObjectGraph` may hold U+0000 (a `&#x0;`, as
`XWriter.safe` writes it, or a literal byte) in text, attribute values, comments and CDATA, because `XParser` reads it
there (nre `javax/baja/xml/XParser.java:958-1030`); the `Doc` holds it as U+0000 and carries one `Doc.Warnings` entry at
the first, which every `.bog` consumer prints (`bog-audit` an `XML  WARN  <path>:<line>:<col>` row that
`commissioning-verify` relays as `bog-xml`, each lint rule that reads a `.bog` (lint-bformat-call, lint-write-path `--bog`,
lint-bacnet-status-flags) a WARN row through `lint.XMLWarnings`); a name holding it, and any other document, stay an `*Error`. A rule that returns that `*Error` from `Check` has it printed once, `<lint>: path:line:col: message` (exit 3),
not behind the engine's `cannot scan <path>: <rule>:` prefix. Writing XML and XPath are out of scope. `TestParityExpatSuite` (`XMLSRC_EXPAT_SUITE` = niagara-go's
`internal/pyxml/testdata/xmlerrors.json`) checks the well-formedness verdict against expat; `TestSweepRealFiles`
(`XMLSRC_SWEEP_ROOTS`) opens real client and module files. `bog-audit.sh` (`internal/bogaudit`) reads station bogs through it. The first consumer is `lint-agent-on-shape.sh` (`rules/agentonshape`: every `<on>` element of each module-include.xml, a malformed file a positioned `path:line:col` error, exit 3); the second is `lint-agent-on-include-sync.sh` (`rules/agentonincludesync`, G99: each part's module-include.xml `<type class>` line against its sources' `@NiagaraType` `@AgentOn` types, read with `javasrc.Tokens`; its `test-type-in-prod` sub-check FAILs a production `<type>` whose class is under the part's `srcTest/` or in its moduleTest-include.xml, and verify-module's `moduletest` row reuses it through `agentonincludesync.PartTestLeaks`); the third is `lint-bacnet-status-flags.sh` (`rules/bacnetstatusflags`, G36: every `*.bog` under a station directory, BACnet Present_Value proxies whose point facets lack `statusFlags=true`, one row per device); `split-package-check.sh` only looks for its build markers by name and reads no XML.
