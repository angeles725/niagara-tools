package servletwriteguard

import (
	"cmp"
	"regexp"
	"slices"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// Which object an expression names. A check guards a write only when both name the same one: the same text
// without casts, outer parentheses, `this.` and views.

// object is what the expression [from, to) names, "" when it names none: nothing guards it and it guards
// nothing.
func (a *analysis) object(from, to int) string {
	from, to = a.bare(from, to)
	if to-from > 2 && a.toks[from].Text == "this" && a.toks[from+1].Text == "." {
		from += 2
	}
	ts := slices.Clone(a.toks[from:to])
	for i := range ts {
		if v := a.refs[from+i]; v != nil {
			if v.sets > 1 {
				return ""
			}
			ts[i].Text = cmp.Or(v.alias, v.name)
		}
	}
	e := views.ReplaceAllString(linescan.Render(ts), "")
	if e == "this" || e == "super" {
		return ""
	}
	return e
}

// bare drops the outer parentheses and leading casts of [from, to).
func (a *analysis) bare(from, to int) (int, int) {
	for from < to && a.toks[from].Text == "(" {
		switch c := linescan.CloseParen(a.toks, from); {
		case c == to-1:
			from, to = from+1, to-1
		case c < to-1 && (a.toks[c+1].Text == "(" || a.toks[c+1].Kind != javasrc.TokPunct):
			from = c + 1
		default:
			return from, to
		}
	}
	return from, to
}

// views read the same object through an Ord target, a reference or a slot value.
var views = regexp.MustCompile(`(\.(get|getComponent|asComponent)\(\))+$`)

// The caller: getUser() asked of a parameter (op, cx, req) or of the servlet's own request.
var caller = regexp.MustCompile(`^(\$.*\.|(getRequest\(\)\.)?)getUser\(\)$`)

func isUser(e string) bool { return caller.MatchString(e) }

// nulls rewrites the other forms of no user, (Context) null, Context.nullContext and new BasicContext(), to
// null.
func nulls(toks []javasrc.Token) []javasrc.Token {
	out := toks[:0]
	for _, t := range toks {
		n := len(out)
		switch {
		case t.Text == "nullContext":
			for n > 1 && out[n-1].Text == "." {
				n -= 2
			}
			t.Text = "null"
		case t.Text == "null" && n > 2 && out[n-1].Text == ")" && out[n-2].Text == "Context":
			for n > 1 && out[n-1].Text != "(" {
				n--
			}
			n--
		case t.Text == ")" && n > 2 && out[n-1].Text == "(" && out[n-2].Text == "BasicContext" && out[n-3].Text == "new":
			n -= 3
			t = javasrc.Token{Kind: javasrc.TokIdent, Line: t.Line, Text: "null"}
		}
		out = append(out[:n], t)
	}
	return out
}
