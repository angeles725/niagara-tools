package jobsubmitcallback

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// property are the callbacks of a component that fire on a slot change.
var property = map[string]bool{"changed": true, "added": true, "removed": true}

// pollNames are the poll and ping callbacks of the driver framework (BDevice.ping/pingOk/pingFail, doPing,
// BProxyExt.readOk/readFail, the poll scheduler's poll/pollOk/pollFail).
var pollNames = map[string]bool{"doPing": true, "ping": true, "pingOk": true, "pingFail": true, "poll": true,
	"pollOk": true, "pollFail": true, "readOk": true, "readFail": true}

// callbacks maps the index in decls of every callback method to how a row names it: the seeds, then (to any depth) the
// same-class methods a callback calls by bare name.
func callbacks(toks []javasrc.Token, decls []javasrc.Decl) map[int]string {
	ticks := linescan.ScheduledActions(toks)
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
	for i, r := range linescan.Reach(toks, decls, seeds) {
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

func hasParam(d javasrc.Decl, typ string) bool {
	for _, p := range d.Params {
		if p == typ {
			return true
		}
	}
	return false
}

func lowerFirst(s string) string { return strings.ToLower(s[:1]) + s[1:] }
