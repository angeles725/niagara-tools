package n4kit

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/modulecontext"
)

// contextHelp is `n4kit --context-json --help`; go/cmd/n4kit/CONTEXT.md carries it verbatim.
const contextHelp = `usage: n4kit --context-json [--px-only] [--existing-facade] [--budget <bytes>] <request ...>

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
	"unrouted":            "no supported intent (supported: dashboard)",
	"insufficient_budget": "the budget cannot hold the mandatory constraints; narrow the request",
	"source_unavailable":  "no kit source could be read; the evidence is missing, not absent",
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
		fmt.Fprintf(s.Err, "n4kit: --context-json: %s\n", why)
	}
	return code
}

// contextRequest parses the leading flags and joins the rest into the request text.
func contextRequest(args []string) (modulecontext.Request, bool) {
	req := modulecontext.Request{Budget: modulecontext.DefaultBudget}
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "--px-only":
			req.Controls = append(req.Controls, modulecontext.PXOnly)
		case "--existing-facade":
			req.Controls = append(req.Controls, modulecontext.ExistingFacade)
		case "--budget":
			n, err := strconv.Atoi(strings.Join(args[1:min(2, len(args))], ""))
			if err != nil || n < 1 || n > modulecontext.MaxBudget {
				return req, false
			}
			req.Budget, args = n, args[1:]
		default:
			return req, false
		}
		args = args[1:]
	}
	req.Text = strings.Join(args, " ")
	return req, req.Text != "" && len(req.Text) <= modulecontext.MaxRequest && !strings.ContainsRune(req.Text, 0)
}
