# P6 — bounded context for a module request

`n4kit --context-json` routes one request to an intent, plans the evidence that intent needs, reads it from eight
fixed tracked files and fits it to a byte budget. It returns cited excerpts, never a whole guide, and it uses no model.
It covers dashboards and six literal operations. Immediately negated phrases do not route; signing and gate
evidence take priority on a short budget. The default CLI is unchanged.
See the [selector](../../go/internal/modulecontext/modulecontext.go).

## Examples

```bash
build-n4-module-kit/toolbelt/n4kit.sh --context-json "I need a dashboard module."
build-n4-module-kit/toolbelt/n4kit.sh --context-json "Necesito un módulo de dashboard."
build-n4-module-kit/toolbelt/n4kit.sh --context-json --px-only "I need a dashboard module."
build-n4-module-kit/toolbelt/n4kit.sh --context-json "I need a dashboard module. PX only."
build-n4-module-kit/toolbelt/n4kit.sh --context-json "Necesito un módulo de dashboard. Usa la fachada existente."
build-n4-module-kit/toolbelt/n4kit.sh --context-json --existing-facade --budget 2048 dashboard
build-n4-module-kit/toolbelt/n4kit.sh --context-json "Compila para Niagara 4.15 y firma con Ángeles."
build-n4-module-kit/toolbelt/n4kit.sh --context-json "Investigate why it fails."
```

## Help (`n4kit --context-json --help`)

```text
usage: n4kit --context-json [--px-only] [--existing-facade] [--budget <bytes>] [--module <dir>] <request ...>

Selects bounded, cited kit evidence for one module request and prints it as one n4.result/v1 JSON object
on stdout, diagnostics on stderr. Read-only and offline: it never runs a tool, a model, gradle or a
deploy, and reads eight fixed tracked files below the repository of $N4KIT_ROOT and, only with --module,
that module's *.java, *.js, module-include.xml, BUILD-STATE.md, .build-targets, gradle.properties and
settings.gradle.kts, the baja.jar of a niagara_home they name, and the type index (never a key,
profile, password, store or .env file). The request is never echoed or used as a path. Intents:
  dashboard   the keyword dashboard or tablero
  operations  these literal requests (Spanish or English), which combine with each other and with dashboard:
    build-4.15            "Compila para Niagara 4.15"            "Build for Niagara 4.15" (4.15.x too)
    sign-angeles          "Firma con Ángeles"                    "Sign (it) with Angeles"
    install-test-station  "Instálalo en la estación de pruebas"  "Install it on the test station"
    check-works           "Comprueba que funciona"               "Check that it works"
    investigate-failure   "Investiga por qué falla"              "Investigate why it fails"
    optimize-build        "Optimiza la compilación"              "Optimize the build"
A phrase right after no, nunca, not, never or don't (no punctuation between) is negated and does not
route; no other negation is understood. A historical signer is evidence of a past build, never current
or an authorization; it is shown only to a request that names it (accents folded; Los Angeles is a
place, not the signer). Live work, installation and signing stay separate, authorized decisions.

  --px-only          a PX view: no facade, servlet, SPA or extra profile is planned
                     (also when the request says "PX only" or "solo PX")
  --existing-facade  reuse the existing facade: no second facade is planned
                     (also when the request says "existing facade" or "fachada existente")
  --budget <bytes>   evidence budget, 1-65536 (default 4096); the constraints are always kept, and
                     signing and gate evidence comes before secondary excerpts
  --module <dir>     add types: the framework types the module under <dir> names (Java imports and slot
                     annotations, module:Type strings, <on type>), most used first, with the kind, type and
                     default and flags of their slots; at most 4096 bytes, outside --budget. The Niagara
                     version is the one <dir> states (BUILD-STATE.md, .build-targets, niagara_home, Gradle
                     plugin pin), else the only installed index; the first line says which. The index is read
                     from $NIAGARA_TYPEINDEX_DIR or the kit's cache; without an index for the version, types
                     is one "not verified" line and the status and exit stay the same

Flags come first. A separate argument after the request that starts with - (for example a late
--budget 400) is a usage error, never request text or a silent default; quote prose that holds one.

Exits (shared classes):
  0  selected             at least one excerpt fits (complete tells whether any is missing)
  2  usage                wrong arguments, or an option after the request
  3  unrouted             no supported intent or operation request
     insufficient_budget  the budget cannot hold the constraints, or holds no readable excerpt
     source_unavailable   no excerpt could be read (unavailable, linked, oversized or changed source)

Fields: schema, producer, revision, operation "context", mode "select", sharedExit, status, intent,
topics (with an operation request), controls, complete, truncated, needs, constraints, evidence [{need, source, line, grade, excerpt,
bytes, clipped}], omissions [{need, source, reason}], exclusions, unknowns, disagreements, corpus
{status (not_queried without dashboard), versions, locator}, budget {unit, limit, used}, findings, effects {station, local, applied};
types (lines of text, only with --module).
An excerpt holds at most 480 bytes; clipped marks a cut one, and truncated is then set.
```

## What it selects for `dashboard`

A control comes from its flag or from the request words: `PX only`, `only PX`, `solo PX`, `PX solo`, `solamente PX`,
`únicamente PX`, `existing facade`, `fachada existente` (accents and case folded, adjacent words). The words are
matched literally: a negation such as "not PX only" is not understood, so use the flags when in doubt. `controls`
lists the flags first, then the words, without duplicates.

| Control | Evidence, in priority order | Excluded |
|---|---|---|
| none | `facade`, `ux`, `servlet-registration`, `spa-resources`, `dependencies`, `checks` | — |
| `--existing-facade` | `facade-contract` replaces `facade` | `facade` |
| `--px-only` | `px-rules`, `checks` | `facade`, `ux`, `servlet-registration`, `spa-resources`, `dependencies` |

`--px-only` takes precedence over `--existing-facade`.

`dependencies` cites the MinimalDash Gradle example in the dashboard guide, not the `rt,ux` build profiles.
It shows how the servlet depends on `web-rt`, the rt facade and the compile-only servlet API. The fixture does
not establish the target distribution or require a second facade. If the example is missing from the guide,
`dependencies` is omitted with `anchor_missing`.

The sources are `build-n4-module-kit/types/dashboard.md` (graded `live-doctrine`), the generated
`build-n4-module-kit/quickref/dashboard.md` and the lab plan `n4-platform/README.md`. Each packet cites `source` and
`line`. An excerpt holds at most 480 bytes, and `clipped` marks a cut excerpt. The four constraints (`read-only`,
`no-inference`, `facade-no-logic`, `reuse-first`) are always returned whole. A constraint whose line cannot be
resolved keeps `line` 0 and adds the finding `constraint.unresolved`.

## What it selects for an operation request

Evidence in priority order for a single topic:

- `build-4.15`: `limits-415`, `toolchain-415` (Gradle 7.6 wrapper, plugin 7.6.22), `distribution-415` (4.15.6.20),
  `isolation-415` (Java 8) — [GRADLE-415.md](GRADLE-415.md).
- `sign-angeles`: `approved-signer` ([NEXT-GATES.md](NEXT-GATES.md)), `signing-properties` (`build-verify.md`,
  two lines), `expected-signer` (`build-verify.md`), `signer-history` (`BUILD-STATE.src.md`, graded `historical`),
  `signer-negative-control` (`GRADLE-415.md`).
- `install-test-station`: `test-window`, `mcp-n4`, `install-order`, `console` — `NEXT-GATES.md`.
- `check-works`: `verify-gate`, `expected-signer`, `mcp-n4`, `install-order`.
- `investigate-failure`: `failure-triage`, `stop-on-mismatch` — reproduce before inferring the cause.
- `optimize-build`: `single-probe`, `timing-limits` (`PURE-TIMING.md`), `not-speed-trial` (`GRADLE-415.md`).

Only the literal phrases in the help route, after case and accent folding; another version (`4.14`, `4.150`) or
another signer (`Firma con Pedro`) stays `unrouted`. A phrase right after `no`, `nunca`, `not`, `never` or `don't`, with
no punctuation between, is negated and skipped: `No compila para Niagara 4.15` and `Do not sign with Angeles` stay
`unrouted`, `No, sign it with Angeles` routes, and no other negation is understood.

Topics combine with each other and with `dashboard`, whose controls, exclusions and corpus lookup are unchanged.
Evidence shared by two topics appears once. A request naming two or more topics takes each topic's lead first,
in list order: `limits-415`; `approved-signer`, `signing-properties`, `expected-signer`;
`test-window`, `install-order`; `verify-gate`, `expected-signer`; `failure-triage`; `not-speed-trial`. The rest
follows in list order, so the signer history, the negative control, `mcp-n4` and `console` are the first to go on a
short budget. Once a lead does not fit, no later secondary operational excerpt is taken, however small, so a short
budget never shows the signer history in place of the signing or gate guidance; this also holds for `sign-angeles`
alone, whose first three needs are its lead. Any other single topic keeps the plain greedy fit.

An operational request without `dashboard` gets no UI need, no `facade-no-logic`, no `ui-profile` or
`operator-writes` unknown and no corpus lookup (`corpus.status` `not_queried`). Its constraints are `read-only`,
`no-inference`, `reuse-first`, `no-secrets`, `history-not-authority` and `live-separate`, kept whole on any budget.

A packet that names the historical signer is withheld (omission reason `withheld`) unless the request names it,
so a build-only request never sees an alias. The check folds case and accents and looks at words: any word holding
`angeles` (`Ángeles`, `angelessigner`, `ANGELESS`) withholds the packet, except the place name `Los Angeles`
(`Los Ángeles`). Each topic adds its own unknowns, such as `target-patch`, `approved-signer`, `signing-profile`,
`test-station`, `authorization` or `failing-command`.

## Type facts of a module (`--module <dir>`)

`types` is a list of lines about the module under `<dir>`: each framework `module:Type` that its Java imports and slot
annotations, its `module:Type` strings and the `<on type>` of `module-include.xml` name, most used first, with the
kind, type, default and flags of each slot as the [type index](../../build-n4-module-kit/toolbelt/type-index.sh) holds
them. A type the index lacks is a `not found in the index` row.

Flags are the names of `javax.baja.sys.Flags` in brackets, as in `[TRANSIENT|SUMMARY]`. A slot without brackets has a
source that states no flag; `[flags unknown]` marks a slot whose source states nothing. An index built before flags
were recorded marks no slot: the first line says they are unknown and names the rebuild command. Slots that differ only
in a trailing number and share kind, type, default and flags are one line, as in `in2..in7, in9, in11..in15`.

The Niagara version is the first that the files of `<dir>` state:

1. `niagara_target` in `BUILD-STATE.md`, recorded for the module:

   ```text
   <!-- build-state.v1 -->
   module: <Module>
   niagara_target: 4.15.6.20
   <!-- /build-state.v1 -->
   ```

2. the blocks of `.build-targets`: their `niagara_target`, else the version of their `niagara_home`;
3. the version of `niagara_home` in `gradle.properties`;
4. the release of the Gradle plugin pinned in `gradle.properties` or `settings.gradle.kts` (7.3.40 is 4.13, 7.6.17 is
   4.14, 7.6.22 is 4.15), which is what a new scaffold records.

With no statement, the only installed index is used. The first line of `types` says which version was used, where it
came from and which index served it; a version given as `x.y` takes the newest index of that release, and the line says
so. An index of another release is never used.

`types` is a single `type facts: not verified:` line when the version has no index or an unreadable one, when nothing
states a version and the installed indexes are not exactly one, when `.build-targets` blocks record different releases,
or when `BUILD-STATE.md` or `.build-targets` cannot be read. It names the build command when the index is the problem.
Status, exit code and every other field are those of the same request without `--module`.

The section holds at most 4096 bytes, outside `--budget`, and at most 12 slot lines per type (the type's own slots
first). Its last line counts the types that did not fit. The rows of types the index lacks take their room first; if
even those do not fit, the count says how many of the left-out types were not found. Limits: a type named only by its
fully qualified name, built at run time, or written in a `.bog`, `.px` or palette is not read.

## Missing evidence stays explicit

- **Budget:** the constraints are counted first. Packets are then taken greedily in priority order; one that does not
  fit becomes an omission with reason `budget`, a smaller later one may still fit (except an operational secondary
  after a missed lead, above), and `truncated` is set. If the
  constraints alone exceed the budget, or no readable excerpt fits beside them, the status is `insufficient_budget`
  (exit 3) and the constraints are still returned. At least one packet is needed for `selected`.
- **Sources:** an unreadable, linked, oversized or changed source yields the omission reasons `unavailable`,
  `unsafe_link`, `too_large`, `anchor_missing` or `withheld`. With no packet and no budget omission, the status is
  `source_unavailable` (exit 3).
- **Syntax:** flags come first. A separate argument after the request that starts with `-` (`dashboard --budget 400`)
  is a usage error (exit 2), so a late option is never read as request text or replaced by the default. Prose that
  contains an option must be one quoted argument.
- **Corpus:** the optional `niagara-go` lookup is an injected interface. No lookup is configured in the command, so
  `corpus.status` is `unavailable`. A `miss` or `unavailable` answer adds `corpus.<status>` to `unknowns` and never
  establishes absence. A `conflicting_version` answer adds a disagreement. Only a `hit` with every packet present
  sets `complete`.
- **Unknowns** of a dashboard request always name `target-distribution`, `operator-writes` and `existing-module`;
  the selector does not look for an existing module. `ui-profile` is also unknown unless `--px-only` is given.

## Check the live-work citations offline

After editing [NEXT-GATES](NEXT-GATES.md), check the full checkout. The dispatch export includes the Go tests
and synthetic documents, not the real operational guides. Exit 0 alone can hide `anchor_missing`. From the NEXT
root in the [lab environment](../README.md), set `N4KIT` to the absolute path of the lab-built binary:

```bash
export N4KIT_ROOT="$PWD/build-n4-module-kit"
"$N4KIT" --context-json 'Install it on the test station' | /usr/bin/python3 -I -B -c '
import json, sys
p = json.load(sys.stdin)
assert not p["omissions"], p["omissions"]
assert [e["need"] for e in p["evidence"]] == ["test-window", "mcp-n4", "install-order", "console"]
assert all(not e["clipped"] for e in p["evidence"])
'
```

This selects guidance. It never contacts a station or authorizes an install.

## Dashboard handoff check

Compare the final answer with the selected evidence. In the [role trial](AGENT-TRIAL.md), a model cited the
right example but still omitted the actual dependencies.

- For a servlet-backed SPA, require the plan to name the rt facade, ux resources, `BWebServlet` registration via
  `getServletName()`, and the relevant checks. A profile list is not a dependency list. The
  [MinimalDash example](../../build-n4-module-kit/types/dashboard.md) uses `nre` and `baja` in both parts, plus
  `web-rt`, the rt project and a compile-only servlet API in ux. Verify versions for the target.
- For an existing read-only facade, identify the existing contract instead of adding another facade or write
  endpoints. For PX only, do not add servlet or SPA profiles.
- If a required excerpt is missing or clipped, check the cited guide and target before proceeding. A selected
  packet is not a complete plan or permission to deploy.

## Limits

Keyword routing for `dashboard`, six literal operation requests (only an immediate negation is understood),
literal control phrases and a request of at most 512 bytes. The command reads `$N4KIT_ROOT` only to locate the
repository; its one path argument is `--module`. It performs no write, build, signing, deploy, station access or tool
run, and reads no key, profile, password, store or `.env` file.

Intentional wording changes in this version: the help lists the operation requests, and the `unrouted` diagnostic
reads `no supported intent (supported: dashboard and the operation requests in --help)`. The JSON of a
dashboard-only or unrouted request kept its schema. The selection follow-up reorders `sign-angeles` and combined
requests as above and adds the negation rule. The signer check applies to dashboard excerpts too: accented signer
references can now be withheld and the place name Los Angeles can now be shown. In a mixed request, dashboard
evidence still comes first; the priority rule orders the operational portion only.

The differential against `a7962e71f` is in `n4-platform/.lab/selection-fix-*/`. Smoke packets on the tracked guides
and the differential check against `HEAD` are kept in the private lab under `n4-platform/.lab/context-t6/`.
The P2 dispatch replay includes this page. With `N4KIT_CHECK=1`, `TestContextJSONDocCarriesTheHelp` requires
the exact help text here and no copy of this page in `go/`.
