# n4kit --context-json — bounded context for a module request

`n4kit --context-json` routes one request to an intent, plans the evidence that intent needs, reads it from three
fixed kit files and fits it to a byte budget. It returns cited excerpts, never a whole guide, and it uses no model.
The selector is [go/internal/modulecontext](../../internal/modulecontext/modulecontext.go). The default CLI is
unchanged.

```bash
build-n4-module-kit/toolbelt/n4kit.sh --context-json "I need a dashboard module."
build-n4-module-kit/toolbelt/n4kit.sh --context-json "Necesito un módulo de dashboard."
build-n4-module-kit/toolbelt/n4kit.sh --context-json --px-only "I need a dashboard module."
build-n4-module-kit/toolbelt/n4kit.sh --context-json "I need a dashboard module. PX only."
build-n4-module-kit/toolbelt/n4kit.sh --context-json "Necesito un módulo de dashboard. Usa la fachada existente."
build-n4-module-kit/toolbelt/n4kit.sh --context-json --existing-facade --budget 2048 dashboard
```

```text
usage: n4kit --context-json [--px-only] [--existing-facade] [--budget <bytes>] <request ...>

Selects bounded, cited kit evidence for one module request and prints it as one n4.result/v1 JSON object
on stdout, diagnostics on stderr. Read-only and offline: it never runs a tool, a model, gradle or a
deploy, and reads only three fixed kit files below the repository of $N4KIT_ROOT. The request is
routed by keyword (dashboard, tablero) and never echoed or used as a path. Intents: dashboard.

  --px-only          a PX view: no facade, servlet, SPA or extra profile is planned
                     (also when the request says "PX only" or "solo PX")
  --existing-facade  reuse the existing facade: no second facade is planned
                     (also when the request says "existing facade" or "fachada existente")
  --budget <bytes>   evidence budget, 1-65536 (default 4096); the constraints are always kept

Exits (shared classes):
  0  selected                                  the evidence fits (complete tells whether any is missing)
  2  usage                                     wrong arguments
  3  unrouted, insufficient_budget, source_unavailable

Fields: schema, producer, revision, operation "context", mode "select", sharedExit, status, intent,
controls, complete, truncated, needs, constraints, evidence [{need, source, line, grade, excerpt,
bytes}], omissions, exclusions, unknowns, disagreements, corpus {status, versions, locator}, budget
{unit, limit, used}, findings, effects {station, local, applied}.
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
| `--px-only` (wins over the other) | `px-rules`, `checks` | `facade`, `ux`, `servlet-registration`, `spa-resources`, `dependencies` |

The sources are `build-n4-module-kit/types/dashboard.md` (graded `live-doctrine`), the generated
`build-n4-module-kit/quickref/dashboard.md` and the lab plan `n4-platform/README.md`. Each packet cites `source` and
`line`. An excerpt holds at most 480 bytes, and `clipped` marks a cut excerpt. The four constraints (`read-only`,
`no-inference`, `facade-no-logic`, `reuse-first`) are always returned whole. A constraint whose line cannot be
resolved keeps `line` 0 and adds the finding `constraint.unresolved`.

## Missing evidence stays explicit

- **Budget:** packets that do not fit become omissions with reason `budget`, and `truncated` is set. If the constraints
  alone exceed the budget, the status is `insufficient_budget` (exit 3) and the constraints are still returned.
- **Sources:** an unreadable, linked, oversized or changed source yields the omission reasons `unavailable`,
  `unsafe_link`, `too_large` or `anchor_missing`. With no packet at all, the status is `source_unavailable`.
- **Corpus:** the optional `niagara-go` lookup is an injected interface. No lookup is configured in the command, so
  `corpus.status` is `unavailable`. A `miss` or `unavailable` answer adds `corpus.<status>` to `unknowns` and never
  establishes absence. A `conflicting_version` answer adds a disagreement. Only a `hit` with every packet present
  sets `complete`.
- **Unknowns** always name `target-distribution`, `operator-writes` and `existing-module`; the selector does not look
  for an existing module. `ui-profile` is also unknown unless `--px-only` is given.

## Limits

One intent, keyword routing (`dashboard`, `tablero`), literal control phrases and a request of at most 512 bytes. The command reads
`$N4KIT_ROOT` only to locate the repository and never takes a path argument. It performs no write, build, deploy,
station access or tool run. Smoke packets on the tracked guides and the differential check against `HEAD` are kept
in the private lab under `n4-platform/.lab/context-t6/`. This page sits next to the command so an export of `go/` (the
P2 dispatch replay) carries it; with `N4KIT_CHECK=1` the n4kit tests require it to hold the help text exactly.
