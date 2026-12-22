package servletwriteguard

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// What a condition proves about permissions. Only the forms below are understood; anything else proves
// nothing, so the write after it keeps its row.

// proven holds the variables of the objects a passed check asked about, anyObject when it names none, and
// userGlobal for the user's own global permissions. Empty is no check.
type proven map[string]bool

const (
	anyObject  = "#any"
	userGlobal = "#user"
)

// about is a check of the object that expression e names.
func about(e string) proven {
	p := proven(varNames(e))
	if len(p) == 0 {
		p[anyObject] = true
	}
	return p
}

// guards reports whether p checks a receiver naming the variables w: a shared variable, or either side naming
// none (a receiver the lint cannot read, such as getTarget().set(...), matches any).
func (p proven) guards(w map[string]bool) bool {
	named := false
	for n := range p {
		if n == userGlobal || n == anyObject {
			continue
		}
		if len(w) == 0 || w[n] {
			return true
		}
		named = true
	}
	return !named && p[anyObject]
}

// cond is what has passed when the condition [from, to) has the value want.
func (a *analysis) cond(from, to int, want bool) proven {
	for from < to && a.toks[from].Text == "(" && linescan.CloseParen(a.toks, from) == to-1 {
		from, to = from+1, to-1
	}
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
	if a.toks[from].Text == "!" {
		return a.cond(from+1, to, !want)
	}
	return a.operand(from, to, want)
}

// readBit: a test of a read permission allows no write.
var readBit = regexp.MustCompile(`^(has[A-Za-z]*Read|(operator|admin)Read|(OPERATOR|ADMIN)_READ)$`)

func (a *analysis) reads(from, to int) bool {
	return slices.ContainsFunc(a.toks[from:to], func(t javasrc.Token) bool { return readBit.MatchString(t.Text) })
}

// local is a variable that holds a decision: a BPermissions value, or a boolean that is true only if it passed.
type local struct {
	p     proven
	perms bool
}

// bind keeps the decision of a declaration `Type name = …;`; a name assigned more than once holds none.
func (a *analysis) bind(i int, assigned map[string]int) {
	name := a.toks[i-1].Text
	if assigned[name] != 1 || !a.declares(i-1) {
		return
	}
	end := a.exprEnd(i + 1)
	p, tail, value := a.source(i+1, end)
	perms := len(p) > 0 && value && tail == end && chainStart(a.toks, end) <= i+1
	if !perms {
		p = a.cond(i+1, end, true)
	}
	if len(p) > 0 {
		a.vars[name] = local{p, perms}
	}
}

// operand reads a chain of names and calls, or a local that holds a decision. Only a true one proves anything.
func (a *analysis) operand(from, to int, want bool) proven {
	if !want || chainStart(a.toks, to) > from || a.reads(from, to) {
		return nil
	}
	if v, ok := a.vars[a.toks[from].Text]; ok {
		if v.perms && decides(a.toks[from+1:to]) || !v.perms && to == from+1 {
			return v.p
		}
		return nil
	}
	p, tail, value := a.source(from, to)
	if value && decides(a.toks[tail:to]) || !value && tail == to {
		return p
	}
	return nil
}

// decides reports whether ts asks a BPermissions value a question: .hasOperatorWrite(), .has(…), .isSuperUser().
func decides(ts []javasrc.Token) bool {
	return len(ts) > 2 && ts[0].Text == "." && (strings.HasPrefix(ts[1].Text, "has") || ts[1].Text == "isSuperUser") &&
		ts[2].Text == "("
}

// source is the first permission call of the chain [from, to) outside brackets: what it proves, the token after
// its ")", and whether it answers a BPermissions value (else a boolean).
func (a *analysis) source(from, to int) (p proven, tail int, value bool) {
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
		if p, value = a.call(from, i, end); p != nil {
			return p, end + 1, value
		}
	}
	return nil, to, false
}

// call is what the call at token i proves, in a chain that starts at from; end is its ")".
func (a *analysis) call(from, i, end int) (proven, bool) {
	name, line := a.toks[i].Text, a.toks[i].Line+1
	if end >= len(a.toks) || isSelf(linescan.Render(a.toks[from:end+1]), a.al[line]) {
		return nil, false
	}
	args := linescan.ArgRanges(a.toks, i+1)
	arg := func(n int) string { return linescan.Render(a.toks[args[n][0]:args[n][1]]) }
	var recv string
	if i > from {
		recv = linescan.Render(a.toks[from : i-1])
	}
	switch {
	case name == "getPermissions" && recv != "" && len(args) == 0:
		return proven{userGlobal: true}, true
	case name == "getPermissions" && recv != "" && arg(0) != "null":
		return about(recv), true
	case name == "getPermissionsFor" && len(args) == 1:
		return about(arg(0)), true
	case (name == "canWrite" || name == "canInvoke") && recv != "" && len(args) == 0 && !a.contextless[line]:
		return about(recv), false
	case name == helperName && a.trusted[name] && len(args) > 0:
		return about(arg(0)), false
	case name == userHelper && a.trusted[name]:
		return proven{userGlobal: true}, false
	}
	return nil, false
}
