package linescan

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// property are the callbacks of a component that fire on a slot change.
var property = map[string]bool{"changed": true, "added": true, "removed": true}

// pollNames are the poll and ping callbacks of the driver framework (BDevice.ping/pingOk/pingFail, doPing,
// BProxyExt.readOk/readFail, the poll scheduler's poll/pollOk/pollFail).
var pollNames = map[string]bool{"doPing": true, "ping": true, "pingOk": true, "pingFail": true, "poll": true,
	"pollOk": true, "pollFail": true, "readOk": true, "readFail": true}

// Callbacks maps the index in decls of every callback method to how a row names it: the seeds, then (to any depth) the
// same-class methods a callback calls by bare name.
func Callbacks(toks []javasrc.Token, decls []javasrc.Decl) map[int]string {
	ticks := ScheduledActions(toks)
	out := map[int]string{}
	for i, d := range decls {
		switch {
		case property[d.Name] && hasParam(d, "Property"):
			out[i] = article(d.Name) + " " + d.Name + "() callback"
		case strings.HasPrefix(d.Name, "do") && len(d.Name) > 2 && ticks[lowerFirst(d.Name[2:])] != "":
			name := lowerFirst(d.Name[2:])
			out[i] = "a ticket handler (" + ticks[name] + " names " + name + ")"
		case pollNames[d.Name]:
			out[i] = "a poll/ping callback (" + d.Name + "())"
		default:
			continue
		}
	}
	var seeds []int
	for i := range decls {
		if _, ok := out[i]; ok {
			seeds = append(seeds, i)
		}
	}
	for i, r := range Reach(toks, decls, seeds) {
		if i != r {
			out[i] = decls[i].Name + "(), called from " + out[r]
		}
	}
	return out
}

func article(name string) string {
	if name == "added" {
		return "an"
	}
	return "a"
}

// Enclosing is the index of the innermost declaration whose body holds token at, and whether there is one.
func Enclosing(decls []javasrc.Decl, at int) (int, bool) {
	best := -1
	for i, d := range decls {
		if at >= d.Body[0] && at < d.Body[1] && (best < 0 || d.Body[0] > decls[best].Body[0]) {
			best = i
		}
	}
	return best, best >= 0
}

func hasParam(d javasrc.Decl, typ string) bool {
	for _, p := range d.Params {
		if p == typ {
			return true
		}
	}
	return false
}

func lowerFirst(s string) string { return strings.ToLower(s[:1]) + s[1:] }

// PropertyParam is the name of the Property parameter of the declaration d ("" when it has none).
func PropertyParam(toks []javasrc.Token, d javasrc.Decl) string {
	for k := d.Body[0] - 1; k >= 2 && d.Body[0]-k < 40; k-- {
		if toks[k].Text == "Property" && toks[k+1].Kind == javasrc.TokIdent && toks[k-1].Text != "." {
			return toks[k+1].Text
		}
		if toks[k].Text == ";" || toks[k].Text == "}" {
			break
		}
	}
	return ""
}
