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
	// askedBit: the write or invoke bit that check(target, bit) and has(bit) must show.
	askedBit = regexp.MustCompile(`^((operator|admin)(Write|Invoke)|(OPERATOR|ADMIN)_(WRITE|INVOKE)|"[rwiRWI]*[wiWI][rwiRWI]*")$`)
)

// allow is what a passed test [from, to) of the object on proves, by its words. has(…) and check(…) must show a
// write or an invoke bit.
func (a *analysis) allow(on string, from, to int) proven {
	words := a.words(from, to)
	asks := slices.Contains(words, "has") || slices.Contains(words, "check")
	if on == "" || slices.ContainsFunc(words, readBit.MatchString) || asks && !slices.ContainsFunc(words, askedBit.MatchString) {
		return nil
	}
	return proven{{on, slices.ContainsFunc(words, invokeBit.MatchString)}: true}
}

// words are the tokens of [from, to), a local standing for its value.
func (a *analysis) words(from, to int) []string {
	var out []string
	for i := from; i < to; i++ {
		if v := a.refs[i]; v != nil && v.value[1] > 0 && v.value[1] <= i {
			out = append(out, a.words(v.value[0], v.value[1])...)
		} else {
			out = append(out, a.toks[i].Text)
		}
	}
	return out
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

// operand reads a chain of names and calls, or a local that holds a decision. Only a true one proves anything.
func (a *analysis) operand(from, to int, want bool) proven {
	if !want || chainStart(a.toks, to) > from {
		return nil
	}
	if v := a.refs[from]; v != nil && (v.perms != "" || v.passed != nil) {
		if v.perms != "" && decides(a.toks[from+1:to]) {
			return a.allow(v.perms, from+1, to)
		}
		if to == from+1 {
			return v.passed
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
	case name == "getPermissions" && len(args) > 0 && arg(0) != "null" && arg(0) != "":
		return recv, true
	case name == "getPermissionsFor" && len(args) == 1 && isUser(recv):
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
