// The places of the no-Context rows of lint-null-context-write and the types a file declares (nocontext.go has the rows).

package nullcontext

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// executors are the methods that hand a task to a thread; the argument range of such a call is a thread body.
var executors = map[string]bool{"execute": true, "submit": true, "schedule": true, "scheduleAtFixedRate": true,
	"scheduleWithFixedDelay": true, "invokeLater": true, "runAsync": true, "supplyAsync": true}

var handlerNames = map[string]bool{"doGet": true, "doPost": true, "doPut": true, "doDelete": true, "service": true}

// places lists the stretches that run with no user, a thread body before a task before a handler: a line has one row, the
// first place that holds it names it.
func places(s *seeds) []place {
	var out []place
	for _, d := range s.decls {
		if d.Name == "run" && len(d.Params) == 0 {
			out = append(out, place{rng: d.Body, desc: "run(), a thread body", thread: true})
		}
	}
	for k := 0; k+1 < len(s.toks); k++ {
		callee, open := "", -1
		switch t := s.toks[k]; {
		case t.Text == "new" && s.toks[k+1].Text == "Thread" && k+2 < len(s.toks) && s.toks[k+2].Text == "(":
			callee, open = "new Thread()", k+2
		case s.toks[k+1].Text == "(" && k > 0 && s.toks[k-1].Text == "." && (executors[t.Text] || worker(s.toks, k)):
			callee, open = t.Text+"()", k+1
		}
		if open > 0 {
			end := linescan.CloseParen(s.toks, open)
			out = append(out, place{rng: [2]int{open, end}, desc: "a task given to " + callee, thread: true})
		}
	}
	for _, d := range s.decls {
		if d.Name == "run" && len(d.Params) == 0 {
			continue
		}
		switch ctx, req := params(d); {
		case req || handlerNames[d.Name]:
			out = append(out, place{rng: d.Body, desc: d.Name + "(), a request handler"})
		case strings.HasPrefix(d.Name, "do") && len(d.Name) > 2 && d.Name[2] >= 'A' && d.Name[2] <= 'Z' && !ctx:
			out = append(out, place{rng: d.Body, desc: d.Name + "(), a do<Action> with no Context parameter"})
		}
	}
	return out
}

// worker: the post( or enqueue( at k is called on a name that holds "worker".
func worker(toks []javasrc.Token, k int) bool {
	return (toks[k].Text == "post" || toks[k].Text == "enqueue") && k >= 2 && strings.Contains(strings.ToLower(toks[k-2].Text), "worker")
}

// params reports whether d takes a Context and whether it takes a request (a WebOp or a servlet request or response).
func params(d javasrc.Decl) (ctx, req bool) {
	for _, p := range d.Params {
		p = p[strings.LastIndex(p, ".")+1:]
		ctx = ctx || p == "Context"
		req = req || p == "WebOp" || p == "HttpServletRequest" || p == "HttpServletResponse"
	}
	return
}

var notType = map[string]bool{"return": true, "new": true, "throw": true, "else": true, "case": true, "assert": true,
	"yield": true, "instanceof": true, "package": true, "import": true}

// declared maps each name the file declares (a field, a local, a parameter) to its type: the type's last name, or "<>"
// for a generic or array type. A name declared twice keeps its last type.
func declared(toks []javasrc.Token) map[string]string {
	out := map[string]string{}
	for k := 1; k+2 < len(toks); k++ {
		if toks[k+1].Kind != javasrc.TokIdent || notType[toks[k+1].Text] {
			continue
		}
		switch toks[k+2].Text {
		case "=", ";", ",", ")", ":":
		default:
			continue
		}
		switch t := toks[k]; {
		case t.Kind == javasrc.TokIdent && !notType[t.Text]:
			out[toks[k+1].Text] = t.Text
		case t.Text == ">" || t.Text == "]":
			out[toks[k+1].Text] = "<>"
		}
	}
	return out
}
