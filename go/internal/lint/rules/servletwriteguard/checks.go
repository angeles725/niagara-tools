package servletwriteguard

import (
	"maps"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// What a condition proves about permissions. Only the forms below are understood; anything else proves
// nothing, so the write after it keeps its row.

// perm is what one passed check allows: the writes of an object (object.go), or only its actions.
type perm struct {
	on     string
	invoke bool
}

// proven is what has passed; empty is no check.
type proven map[perm]bool

// userGlobal is the object of a check of the user's own global permissions.
const userGlobal = "#user"

var (
	// A test of a read permission allows no write, one of an invoke permission only an action. The literals
	// are the strings of BPermissions.make.
	readBit   = regexp.MustCompile(`^(has[A-Za-z]*Read|(operator|admin)Read|(OPERATOR|ADMIN)_READ|"[rR]+")$`)
	invokeBit = regexp.MustCompile(`^(has[A-Za-z]*Invoke|(can|check|operator|admin)Invoke|(OPERATOR|ADMIN)_INVOKE|"[rRiI]*[iI][rRiI]*")$`)
)

// allow is what a passed test of the object on proves, by the names in its tokens [from, to).
func (a *analysis) allow(on string, from, to int) proven {
	invoke := false
	for _, t := range a.toks[from:to] {
		if readBit.MatchString(t.Text) {
			return nil
		}
		invoke = invoke || invokeBit.MatchString(t.Text)
	}
	if on == "" {
		return nil
	}
	return proven{{on, invoke}: true}
}

// cond is what has passed when the condition [from, to) has the value want.
func (a *analysis) cond(from, to int, want bool) proven {
	from, to = a.bare(from, to)
	if from >= to || len(a.split(from, to, "?")) > 1 {
		return nil
	}
	for _, op := range []string{"||", "&&"} {
		parts := a.split(from, to, op)
		if len(parts) == 1 {
			continue
		}
		if (op == "||") == want {
			return nil // only one side is known to be so, nobody knows which
		}
		out := proven{}
		for _, p := range parts {
			maps.Copy(out, a.cond(p[0], p[1], want))
		}
		return out
	}
	if sides := a.split(from, to, "=="); len(sides) == 2 {
		for i, s := range sides {
			if lit := a.toks[s[0]].Text; s[1] == s[0]+1 && (lit == "true" || lit == "false") {
				return a.cond(sides[1-i][0], sides[1-i][1], want == (lit == "true"))
			}
		}
	}
	if a.toks[from].Text == "!" {
		return a.cond(from+1, to, !want)
	}
	return a.operand(from, to, want)
}

// bind keeps what a declaration `Type name = …;` stands for; a name assigned more than once holds nothing.
func (a *analysis) bind(i int, assigned map[string]int) {
	name := a.toks[i-1].Text
	if assigned[name] != 1 || !a.declares(i-1) {
		return
	}
	end := a.exprEnd(i + 1)
	l := local{name: name, from: i, to: a.blockEnd(i), alias: a.standsFor(i+1, end)}
	if l.alias == "" {
		if on, _, tail, value := a.source(i+1, end); value && tail == end && chainStart(a.toks, end) <= i+1 {
			l.perms = on
		} else {
			l.passed = a.cond(i+1, end, true)
		}
	}
	if l.alias != "" || l.perms != "" || l.passed != nil {
		a.locals = append(a.locals, l)
	}
}

// operand reads a chain of names and calls, or a local that holds a decision. Only a true one proves anything.
func (a *analysis) operand(from, to int, want bool) proven {
	if !want || chainStart(a.toks, to) > from {
		return nil
	}
	if l := a.local(a.toks[from].Text, from); l != nil && l.alias == "" {
		if l.perms != "" && decides(a.toks[from+1:to]) {
			return a.allow(l.perms, from+1, to)
		}
		if to == from+1 {
			return l.passed
		}
		return nil
	}
	on, at, tail, value := a.source(from, to)
	if value && decides(a.toks[tail:to]) || !value && tail == to {
		return a.allow(on, at, to)
	}
	return nil
}

// decides reports whether ts asks a BPermissions value a question: .hasOperatorWrite(), .has(…), .isSuperUser().
func decides(ts []javasrc.Token) bool {
	return len(ts) > 2 && ts[0].Text == "." && (strings.HasPrefix(ts[1].Text, "has") || ts[1].Text == "isSuperUser") &&
		ts[2].Text == "("
}

// source is the first permission call of the chain [from, to) outside brackets: the object it asks about, the
// token of its name, the one after its ")", and whether it answers a BPermissions value (else a boolean).
func (a *analysis) source(from, to int) (on string, at, tail int, value bool) {
	depth := 0
	for i := from; i+1 < to; i++ {
		switch a.toks[i].Text {
		case "(", "[":
			depth++
			continue
		case ")", "]":
			depth--
			continue
		}
		if depth != 0 || a.toks[i+1].Text != "(" {
			continue
		}
		end := linescan.CloseParen(a.toks, i+1)
		if on, value = a.call(from, i, end); on != "" {
			return on, i, end + 1, value
		}
	}
	return "", to, to, false
}

// call is the object the call at token i asks about, in a chain that starts at from; end is its ")".
func (a *analysis) call(from, i, end int) (string, bool) {
	name, line := a.toks[i].Text, a.toks[i].Line+1
	if end >= len(a.toks) || isSelf(linescan.Render(a.toks[from:end+1]), a.al[line]) {
		return "", false
	}
	args := linescan.ArgRanges(a.toks, i+1)
	arg := func(n int) string { return a.object(args[n][0], args[n][1]) }
	var recv string
	if i > from {
		recv = a.object(from, i-1)
	}
	switch {
	case name == "getPermissions" && len(args) == 0 && isUser(recv):
		return userGlobal, true
	case name == "getPermissions" && len(args) > 0 && arg(0) != "null":
		return recv, true
	case name == "getPermissionsFor" && len(args) == 1:
		return arg(0), true
	case (name == "canWrite" || name == "canInvoke") && len(args) == 0 && !a.contextless[line]:
		return recv, false
	case name == helperName && a.trusted[name] && len(args) > 0:
		return arg(0), false
	case name == userHelper && a.trusted[name]:
		return userGlobal, false
	}
	return "", false
}
