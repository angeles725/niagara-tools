package n4kit

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/modulecontext"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// contextHelp is `n4kit --context-json --help`; n4-platform/docs/CONTEXT.md carries it verbatim.
const contextHelp = `usage: n4kit --context-json [--px-only] [--existing-facade] [--budget <bytes>] [--module <dir>] <request ...>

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
`

type contextResult struct {
	Schema     string  `json:"schema"`
	Producer   string  `json:"producer"`
	Revision   *string `json:"revision"`
	Operation  string  `json:"operation"`
	Mode       string  `json:"mode"`
	SharedExit int     `json:"sharedExit"`
	modulecontext.Result
	Effects struct {
		Station string   `json:"station"`
		Local   string   `json:"local"`
		Applied []string `json:"applied"`
	} `json:"effects"`
}

var contextExit = map[string]int{"selected": 0, "usage": 2}

var contextWhy = map[string]string{
	"unrouted":            "no supported intent (supported: dashboard and the operation requests in --help)",
	"insufficient_budget": "the budget cannot hold the mandatory constraints; narrow the request",
	"source_unavailable":  "no evidence excerpt could be read (omissions give the reason); it is missing, not absent",
}

// contextJSON implements `n4kit --context-json ...` through modulecontext.Select; look is the optional corpus.
func contextJSON(args []string, s cli.Stdio, look modulecontext.Lookup) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(s.Out, contextHelp)
		return 0
	}
	req, ok := contextRequest(args)
	res := modulecontext.Usage()
	if ok {
		var src modulecontext.Source
		if root := s.Env(RootEnv); root != "" {
			src = modulecontext.DirSource(filepath.Dir(filepath.Clean(root)))
		}
		if req.Module != "" {
			req.IndexDir = typeindex.Dir(s.Env)
		}
		res = modulecontext.Select(req, src, look)
	}
	r := contextResult{Schema: "n4.result/v1", Producer: "n4kit", Revision: revision(), Operation: "context",
		Mode: "select", Result: res}
	r.Effects.Station, r.Effects.Local, r.Effects.Applied = "none", "none", []string{}
	code, known := contextExit[res.Status]
	if !known {
		code = 3
	}
	r.SharedExit = code
	b, err := json.Marshal(r)
	if err != nil { // a fixed shape of strings, ints and bools cannot fail to marshal
		panic(err)
	}
	fmt.Fprintf(s.Out, "%s\n", b)
	if !ok {
		fmt.Fprint(s.Err, "n4kit: --context-json: "+strings.SplitN(contextHelp, "\n", 2)[0]+"\n")
	} else if why := contextWhy[res.Status]; why != "" {
		if res.Status == "insufficient_budget" && res.Budget.Used <= res.Budget.Limit {
			why = "the budget holds the constraints but no evidence excerpt; raise --budget"
		}
		fmt.Fprintf(s.Err, "n4kit: --context-json: %s\n", why)
	}
	return code
}

// contextRequest parses the leading flags and joins the rest, which must hold no option, into the request text.
func contextRequest(args []string) (modulecontext.Request, bool) {
	req := modulecontext.Request{Budget: modulecontext.DefaultBudget}
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "--px-only":
			req.Controls = append(req.Controls, modulecontext.PXOnly)
		case "--existing-facade":
			req.Controls = append(req.Controls, modulecontext.ExistingFacade)
		case "--budget":
			if len(args) < 2 {
				return req, false
			}
			n, err := strconv.Atoi(args[1])
			if err != nil || n < 1 || n > modulecontext.MaxBudget {
				return req, false
			}
			req.Budget, args = n, args[1:]
		case "--module":
			if len(args) < 2 || !lint.IsDir(args[1]) {
				return req, false
			}
			req.Module, args = args[1], args[1:]
		default:
			return req, false
		}
		args = args[1:]
	}
	if slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, "-") }) {
		return req, false // flags come first: an option after the request is never prose or a silent default
	}
	req.Text = strings.Join(args, " ")
	return req, req.Text != "" && len(req.Text) <= modulecontext.MaxRequest && !strings.ContainsRune(req.Text, 0)
}
