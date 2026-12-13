// The token scans of lint-ord-target-context: the permission tests on a context-less OrdTarget (Hits, shared with
// lint-servlet-write-guards) and the unguarded reads of a Context's user (the rule itself is in ordtargetcontext.go).

package ordtargetcontext

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// Hit is a permission test on an OrdTarget resolved with no Context: the 0-based line of the test, the variable it is asked of
// ("" for a call chain), the call that resolved it as written and the test (canRead, canWrite or canInvoke).
type Hit struct {
	Line           int
	Var, How, Call string
}

var tests = map[string]bool{"canRead": true, "canWrite": true, "canInvoke": true}

// Hits lists the permission tests on a context-less OrdTarget, one per line, in token order.
func Hits(toks []javasrc.Token, decls []javasrc.Decl) []Hit {
	var out []Hit
	seen := map[int]bool{}
	for _, d := range decls {
		tainted := map[string]string{} // a variable assigned in the method from a context-less resolve or get
		for k := d.Body[0]; k+2 < d.Body[1]; k++ {
			if toks[k].Kind == javasrc.TokIdent && toks[k+1].Text == "=" && toks[k+2].Text != "=" && toks[k-1].Text != "." {
				if how := lastCall(toks, k+2, linescan.StmtEnd(toks, k+2)); how != "" {
					tainted[toks[k].Text] = how
				}
			}
		}
		for k := d.Body[0] + 2; k+2 < d.Body[1]; k++ {
			if !tests[toks[k].Text] || toks[k-1].Text != "." || toks[k+1].Text != "(" || toks[k+2].Text != ")" || seen[toks[k].Line] {
				continue
			}
			h := Hit{Line: toks[k].Line, Call: toks[k].Text}
			if r := toks[k-2]; r.Kind == javasrc.TokIdent && tainted[r.Text] != "" {
				h.Var, h.How = r.Text, tainted[r.Text]
			} else if r.Text == ")" {
				h.How = lastCall(toks, d.Body[0], k-1)
			}
			if h.How != "" {
				seen[h.Line] = true
				out = append(out, h)
			}
		}
	}
	return out
}

// matchOpen is the index of the ( that the ) at close pairs with.
func matchOpen(toks []javasrc.Token, close int) int {
	depth := 0
	for k := close; k >= 0; k-- {
		switch toks[k].Text {
		case ")":
			depth++
		case "(":
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return -1
}

// lastCall: the expression toks[from:to] (the statement's tokens up to its ;) ends in a call of resolve or get that passes no
// Context, and the call as a row writes it ("resolve(base, null)"); "" when it does not.
func lastCall(toks []javasrc.Token, from, to int) string {
	for to > from && toks[to-1].Text == ";" {
		to--
	}
	if to-1 < from || toks[to-1].Text != ")" {
		return ""
	}
	open := matchOpen(toks, to-1)
	if open < from+1 || toks[open-1].Kind != javasrc.TokIdent || toks[open-1].Text != "resolve" && toks[open-1].Text != "get" {
		return ""
	}
	args := linescan.ArgRanges(toks, open)
	if n := len(args); n > 2 || n == 2 && toks[args[1][0]].Text != "null" || n == 2 && args[1][1]-args[1][0] != 1 {
		return ""
	}
	var parts []string
	for _, a := range args {
		parts = append(parts, render(toks[a[0]:a[1]]))
	}
	return toks[open-1].Text + "(" + strings.Join(parts, ", ") + ")"
}

// render writes tokens back as source: a space between two names, numbers or literals that touch.
func render(ts []javasrc.Token) string {
	var b strings.Builder
	for i, t := range ts {
		if i > 0 && t.Kind != javasrc.TokPunct && ts[i-1].Kind != javasrc.TokPunct {
			b.WriteByte(' ')
		}
		b.WriteString(t.Text)
	}
	return b.String()
}
