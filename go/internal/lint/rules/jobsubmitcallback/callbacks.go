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
	ticks := ticketActions(toks)
	out := map[int]string{}
	root := map[int]string{}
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
		root[i] = out[i]
	}
	for changed := true; changed; {
		changed = false
		for i := range out {
			d := decls[i]
			for _, name := range calls(toks[d.Body[0]:d.Body[1]]) {
				for j, c := range decls {
					if _, done := out[j]; !done && c.Class == d.Class && c.Name == name {
						out[j], root[j], changed = name+"(), called from "+root[i], root[i], true
					}
				}
			}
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

// ticketActions maps the name of each action a Clock.schedule* call names (its third argument, the last name of it) to
// the call as a row writes it.
func ticketActions(toks []javasrc.Token) map[string]string {
	out := map[string]string{}
	for k := 0; k+3 < len(toks); k++ {
		if toks[k].Text != "Clock" || toks[k+1].Text != "." || !strings.HasPrefix(toks[k+2].Text, "schedule") || toks[k+3].Text != "(" {
			continue
		}
		end, depth, arg, last := linescan.CloseParen(toks, k+3), 0, 0, ""
		for j := k + 4; j < end; j++ {
			switch t := toks[j]; {
			case t.Text == "(" || t.Text == "[" || t.Text == "{":
				depth++
			case t.Text == ")" || t.Text == "]" || t.Text == "}":
				depth--
			case t.Text == "," && depth == 0:
				arg++
			case arg == 2 && depth == 0 && t.Kind == javasrc.TokIdent:
				last = t.Text
			}
		}
		if last != "" {
			out[last] = "Clock." + toks[k+2].Text
		}
	}
	return out
}

// calls lists the names called with no receiver (`name(`) or on this (`this.name(`) in a method body.
func calls(body []javasrc.Token) []string {
	var out []string
	for k, t := range body {
		if t.Kind != javasrc.TokIdent || k+1 >= len(body) || body[k+1].Text != "(" {
			continue
		}
		if k == 0 || body[k-1].Text != "." && body[k-1].Text != "new" || k >= 2 && body[k-1].Text == "." && body[k-2].Text == "this" {
			out = append(out, t.Text)
		}
	}
	return out
}
