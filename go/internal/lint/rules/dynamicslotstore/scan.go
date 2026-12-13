// The token scans of lint-dynamic-slot-store: the add calls of a file, the callbacks they sit in (the rule itself is in
// dynamicslotstore.go).

package dynamicslotstore

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// slotAdd is one add( call on a component: the token of add, its line, how a row writes it and what its name argument is.
type slotAdd struct {
	at, line                          int
	call                              string
	literal, null, escaped, transient bool
}

// constant: the name argument is a constant of the code, not data: a name (or a dotted chain) whose last name is upper case
// (WS, AutoSetup.SERVLET_NAME).
func constant(name []javasrc.Token) bool {
	for i, t := range name {
		if i%2 == 0 && t.Kind != javasrc.TokIdent || i%2 == 1 && t.Text != "." {
			return false
		}
	}
	last := name[len(name)-1].Text
	return len(name)%2 == 1 && last == strings.ToUpper(last) && strings.ToLower(last) != last
}

func isB(t string) bool {
	return len(t) > 1 && t[0] == 'B' && t[1] >= 'A' && t[1] <= 'Z' || t == "Component"
}

// components are the names of the file that hold a component: declared with a BXxx or Component type, or assigned from a cast to
// one, new BXxx( or get( / getParent(.
func components(toks []javasrc.Token) map[string]bool {
	out := map[string]bool{}
	for name, t := range linescan.Declared(toks) {
		if isB(t) {
			out[name] = true
		}
	}
	for k := 0; k+4 < len(toks); k++ {
		if toks[k].Kind != javasrc.TokIdent || toks[k+1].Text != "=" || toks[k+2].Text == "=" || k > 0 && toks[k-1].Text == "." {
			continue
		}
		switch {
		case toks[k+2].Text == "(" && isB(toks[k+3].Text) && toks[k+4].Text == ")":
			out[toks[k].Text] = true
		case toks[k+2].Text == "new" && isB(toks[k+3].Text), toks[k+2].Text == "get" || toks[k+2].Text == "getParent":
			out[toks[k].Text] = true
		}
	}
	return out
}

// slotAdds lists the add calls that are slot adds, in token order.
func slotAdds(toks []javasrc.Token, comps map[string]bool) []slotAdd {
	var out []slotAdd
	for k := 1; k+1 < len(toks); k++ {
		if toks[k].Text != "add" || toks[k+1].Text != "(" {
			continue
		}
		recv := ""
		switch p := toks[k-1]; {
		case p.Text == ".":
			if k < 2 || toks[k-2].Kind != javasrc.TokIdent {
				continue
			}
			if r := toks[k-2].Text; r != "this" && !comps[r] || k >= 3 && toks[k-3].Text == "." && r != "this" {
				continue
			} else if r != "this" {
				recv = r + "."
			}
		case p.Kind == javasrc.TokIdent || p.Text == ">" || p.Text == "new":
			continue // a declaration: void add(...)
		}
		args := linescan.ArgRanges(toks, k+1)
		if n := len(args); n != 2 && n != 3 && n != 5 {
			continue
		}
		name := toks[args[0][0]:args[0][1]]
		a := slotAdd{at: k, line: toks[k].Line, call: recv + "add(" + render(name) + ", ...)"}
		a.literal = len(name) == 1 && name[0].Kind == javasrc.TokLiteral
		a.null = len(name) == 1 && name[0].Text == "null" || constant(name)
		for i, t := range name {
			a.escaped = a.escaped || t.Text == "escape" && i > 1 && name[i-2].Text == "SlotPath"
		}
		for _, r := range args {
			for _, t := range toks[r[0]:r[1]] {
				a.transient = a.transient || t.Text == "TRANSIENT"
			}
		}
		out = append(out, a)
	}
	return out
}

// render writes tokens back as source: a space between two names or literals that touch, and around +.
func render(ts []javasrc.Token) string {
	var b strings.Builder
	for i, t := range ts {
		if i > 0 && (t.Kind != javasrc.TokPunct && ts[i-1].Kind != javasrc.TokPunct || t.Text == "+" || ts[i-1].Text == "+") {
			b.WriteByte(' ')
		}
		b.WriteString(t.Text)
	}
	return b.String()
}

var pollNames = map[string]bool{"doPing": true, "ping": true, "pingOk": true, "pingFail": true, "poll": true,
	"pollOk": true, "pollFail": true, "readOk": true, "readFail": true}

var messageNames = map[string]bool{"onMessage": true, "messageArrived": true, "messageReceived": true, "handleMessage": true,
	"onReceive": true, "receive": true, "onData": true, "processMessage": true}

// callbackDecls maps the index in decls of each callback, and each same-class method one calls, to how a row names it.
func callbackDecls(toks []javasrc.Token, decls []javasrc.Decl) map[int]string {
	out := map[int]string{}
	var seeds []int
	for i, d := range decls {
		how := ""
		switch {
		case (d.Name == "changed" || d.Name == "added" || d.Name == "removed") && hasProperty(d):
			how = "a " + d.Name + "() callback"
			if d.Name == "added" {
				how = "an added() callback"
			}
		case strings.HasPrefix(d.Name, "do") && len(d.Name) > 2 && d.Name[2] >= 'A' && d.Name[2] <= 'Z':
			how = "an action handler"
		case pollNames[d.Name]:
			how = "a poll/ping callback"
		case messageNames[d.Name]:
			how = "a message callback"
		}
		if how != "" {
			out[i] = how
			seeds = append(seeds, i)
		}
	}
	for i, r := range linescan.Reach(toks, decls, seeds) {
		if i != r {
			out[i] = "a method that " + decls[r].Name + "() calls (" + out[r] + ")"
		}
	}
	return out
}

func hasProperty(d javasrc.Decl) bool {
	for _, p := range d.Params {
		if p == "Property" {
			return true
		}
	}
	return false
}

// enclosing is the index of the innermost declaration whose body holds token at.
func enclosing(decls []javasrc.Decl, at int) (int, bool) {
	best := -1
	for i, d := range decls {
		if at >= d.Body[0] && at < d.Body[1] && (best < 0 || d.Body[0] > decls[best].Body[0]) {
			best = i
		}
	}
	return best, best >= 0
}

// hasRemove: the class has a remove( call (any receiver); a class the file does not name is searched as the whole file.
func hasRemove(toks []javasrc.Token, classes []javasrc.Class, name string) bool {
	lo, hi := 0, len(toks)
	for _, c := range classes {
		if c.Name == name {
			lo, hi = c.Body[0], c.Body[1]
		}
	}
	for k := lo; k+1 < hi; k++ {
		if toks[k].Text == "remove" && toks[k+1].Text == "(" && (k == 0 || toks[k-1].Kind != javasrc.TokIdent) {
			return true
		}
	}
	return false
}
