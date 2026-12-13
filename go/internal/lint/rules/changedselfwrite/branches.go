// The token scans of lint-changed-self-write: the branches of changed(), the writes in them and the guards before a write
// (the rule itself is in changedselfwrite.go).

package changedselfwrite

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

type branch struct {
	prop string
	rng  [2]int  // token range of the branch statement
	ws   []write // its unguarded writes
}

// write is an unguarded write of prop at a 0-based line: call is how a row names it.
type write struct {
	prop, call string
	line       int
}

func upper(s string) string { return strings.ToUpper(s[:1]) + s[1:] }
func lower(s string) string { return strings.ToLower(s[:1]) + s[1:] }

// propertyParam is the name of the Property parameter of the declaration d ("" when it has none).
func propertyParam(toks []javasrc.Token, d javasrc.Decl) string {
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

// chainLast is the last name of the dotted name that starts at k.
func chainLast(toks []javasrc.Token, k int) string {
	for k+2 < len(toks) && toks[k+1].Text == "." && toks[k+2].Kind == javasrc.TokIdent {
		k += 2
	}
	if k < len(toks) && toks[k].Kind == javasrc.TokIdent {
		return toks[k].Text
	}
	return ""
}

// tested lists the properties a condition compares with p: p == X, X == p, p.equals(X), X.equals(p).
func tested(c []javasrc.Token, p string) []string {
	var out []string
	at := func(k int) string {
		if k < 0 || k >= len(c) {
			return ""
		}
		return c[k].Text
	}
	for j, t := range c {
		if t.Text != p || at(j-1) == "." {
			continue
		}
		switch {
		case at(j+1) == "=" && at(j+2) == "=":
			out = append(out, chainLast(c, j+3))
		case at(j+1) == "." && at(j+2) == "equals" && at(j+3) == "(":
			out = append(out, chainLast(c, j+4))
		case at(j-1) == "=" && at(j-2) == "=" && at(j-3) != "":
			out = append(out, c[j-3].Text)
		case at(j-1) == "(" && at(j-2) == "equals" && at(j-3) == "." && at(j-4) != "":
			out = append(out, c[j-4].Text)
		}
	}
	var keep []string
	for _, n := range out {
		if n != "" && n != p {
			keep = append(keep, n)
		}
	}
	return keep
}

// stmtEnd is the end (exclusive) of the statement that starts at k: a block, or up to the first ; outside brackets.
func stmtEnd(toks []javasrc.Token, k int) int {
	depth := 0
	for j := k; j < len(toks); j++ {
		switch toks[j].Text {
		case "{", "(", "[":
			depth++
		case "}", ")", "]":
			if depth--; depth == 0 && toks[k].Text == "{" {
				return j + 1
			} else if depth < 0 {
				return j
			}
		case ";":
			if depth == 0 {
				return j + 1
			}
		}
	}
	return len(toks)
}

// branches lists the `if` branches in a body whose condition tests a property against p.
func branches(toks []javasrc.Token, body [2]int, p string) []branch {
	var out []branch
	for k := body[0]; k+1 < body[1]; k++ {
		if toks[k].Text != "if" || toks[k+1].Text != "(" {
			continue
		}
		end := linescan.CloseParen(toks, k+1)
		for _, x := range tested(toks[k+2:end], p) {
			if end+1 < len(toks) {
				out = append(out, branch{prop: x, rng: [2]int{end + 1, stmtEnd(toks, end+1)}})
			}
		}
	}
	return out
}

var setFamily = map[string]bool{"set": true, "setBoolean": true, "setInt": true, "setLong": true, "setFloat": true,
	"setDouble": true, "setString": true, "setEnum": true}

// compare are the tokens that make a condition a comparison of two values.
var compare = map[string]bool{"=": true, "<": true, ">": true, "equals": true, "abs": true, "compareTo": true, "equalsIgnoreCase": true}

// guarded: an if between from and at has a condition that names the getter of prop and compares.
func guarded(toks []javasrc.Token, from, at int, prop string) bool {
	for k := from; k+1 < at; k++ {
		if toks[k].Text != "if" || toks[k+1].Text != "(" {
			continue
		}
		names, cmp := false, false
		for j := k + 2; j < linescan.CloseParen(toks, k+1); j++ {
			names = names || toks[j].Text == "get"+upper(prop) || toks[j].Text == "get" && toks[j+1].Text == "(" && toks[j+2].Text == prop
			cmp = cmp || compare[toks[j].Text]
		}
		if names && cmp {
			return true
		}
	}
	return false
}

// own: the call at k has no receiver, or this.
func own(toks []javasrc.Token, k int) bool {
	return k == 0 || toks[k-1].Text != "." && toks[k-1].Text != "new" || k >= 2 && toks[k-2].Text == "this"
}

// direct lists the unguarded writes in toks[rng[0]:rng[1]].
func direct(toks []javasrc.Token, rng [2]int) []write {
	var out []write
	for k := rng[0]; k+1 < rng[1]; k++ {
		t := toks[k]
		if t.Kind != javasrc.TokIdent || toks[k+1].Text != "(" || !strings.HasPrefix(t.Text, "set") || !own(toks, k) {
			continue
		}
		w := write{line: t.Line}
		if setFamily[t.Text] && k+3 < len(toks) && toks[k+2].Kind == javasrc.TokIdent && toks[k+3].Text == "," {
			w.prop, w.call = toks[k+2].Text, t.Text+"("+toks[k+2].Text+", ...)"
		} else if len(t.Text) > 3 && !setFamily[t.Text] {
			w.prop, w.call = lower(t.Text[3:]), t.Text+"()"
		} else {
			continue
		}
		if !guarded(toks, rng[0], k, w.prop) {
			out = append(out, w)
		}
	}
	return out
}

// writes lists the unguarded writes of a branch: its own and, one level, those of the same-class methods it calls.
func writes(toks []javasrc.Token, decls []javasrc.Decl, class string, rng [2]int) []write {
	out := direct(toks, rng)
	for k := rng[0]; k+1 < rng[1]; k++ {
		if toks[k].Kind != javasrc.TokIdent || toks[k+1].Text != "(" || !own(toks, k) {
			continue
		}
		for _, d := range decls {
			if d.Class != class || d.Name != toks[k].Text || d.Name == "changed" {
				continue
			}
			for _, w := range direct(toks, d.Body) {
				out = append(out, write{prop: w.prop, call: d.Name + "() -> " + w.call, line: toks[k].Line})
			}
		}
	}
	return out
}
