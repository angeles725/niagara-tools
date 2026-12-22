package servletwriteguard

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// Which object an expression names. A check guards a write only when both name the same one: the same text
// without casts, outer parentheses, `this.` and views.

// local is a name declared once in a method body, from its declaration to the end of its block.
type local struct {
	name     string
	from, to int
	alias    string // the expression it is another name of
	perms    string // the object whose BPermissions it holds
	passed   proven // what a boolean that is true proves
}

func (a *analysis) local(name string, at int) *local {
	for i := len(a.locals) - 1; i >= 0; i-- {
		if l := &a.locals[i]; l.name == name && l.from < at && at < l.to {
			return l
		}
	}
	return nil
}

// object is what the expression [from, to) names, "" when it names none: nothing guards it and it guards
// nothing.
func (a *analysis) object(from, to int) string {
	from, to = a.bare(from, to)
	if to-from > 2 && a.toks[from].Text == "this" && a.toks[from+1].Text == "." {
		from += 2
	}
	e := views.ReplaceAllString(linescan.Render(a.toks[from:to]), "")
	if e == "this" || e == "super" {
		return ""
	}
	if l := a.local(e, from); l != nil && l.alias != "" {
		return l.alias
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

func isUser(e string) bool { return e == "getUser()" || strings.HasSuffix(e, ".getUser()") }

// standsFor is the expression a local declared as [from, to) is another name of: the user, or what a cast or a
// view reads. A call may answer another object each time, so a cast of one is not another name.
func (a *analysis) standsFor(from, to int) string {
	e := a.object(from, to)
	if isUser(e) || e != linescan.Render(a.toks[from:to]) && !strings.Contains(e, "(") {
		return e
	}
	return ""
}

// nulls rewrites the other forms of no Context, (Context) null and Context.nullContext, to null.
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
		}
		out = append(out[:n], t)
	}
	return out
}
