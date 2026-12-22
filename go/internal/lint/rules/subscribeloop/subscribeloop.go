// Package subscribeloop is lint-subscribe-in-loop (issue #1207, corpus B1271 §1271.3.3, B1474 §1474.7 K10): a
// `subscribe(` call inside a loop whose iteration count nothing caps. Each BOX session is a broker with its own
// subscribers, so a servlet or reader that subscribes every component it finds costs N sessions x N components
// subscribers: a load that grows with the data and the users, not with the module. lint-subscribe-without-
// unsubscribe checks the leak, not the size. toolbelt/lint-subscribe-in-loop.sh is the wrapper and its header is the
// user-facing contract.
//
// A per-file rule over *.java read as javasrc tokens (comments blanked, a literal one token). WARN only, on the
// call's line. A loop is a for, a while, a do and a forEach( call; loops.go finds them and reads their cap. A loop
// is capped when its header bounds it (a comparison with a number, an UPPER_CASE constant or a name that holds max,
// limit, cap or bound; a limit(, subList( or min( call), when its body holds an `if` on such a comparison that
// breaks, continues or returns, or when a `// subscribe-bound: <reason>` comment stands on the loop's or the call's
// line or the comment line above it. A call under several loops is judged against each: one uncapped loop rows it.
// A call that is no loop's is never judged, and a callee that subscribes in another class is not followed.
package subscribeloop

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-subscribe-in-loop"

// Spec registers the rule with the argument contract of toolbelt/lint-subscribe-in-loop.sh.
func Spec() lint.Spec {
	return lint.Spec{
		Rule:      rule{},
		ManyRoots: true,
		Usage:     "usage: lint-subscribe-in-loop.sh [--strict] <src-root>...",
		Select:    lint.Selection{Names: []string{"*.java"}},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const msg = "subscribe( inside a loop with no cap on the number of iterations: each BOX session is a broker with its own " +
	"subscribers, so N sessions are N subscribers per watched component; bound the loop by a constant or a checked limit, " +
	"or state the bound in a // subscribe-bound: <reason> comment (types/logic-authoring.md § Subscribe / unsubscribe symmetry rule)"

var bound = regexp.MustCompile(`subscribe-bound:\s*\S`)

// Check reports each subscribe( call that sits in a loop with no cap, once.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	loops := findLoops(toks)
	var out []lint.Finding
	for i, t := range toks {
		if t.Text != "subscribe" || i+1 >= len(toks) || toks[i+1].Text != "(" || (i > 0 && !callPosition(toks[i-1])) {
			continue
		}
		stated := marked(f.Raw, t.Line)
		for _, l := range loops {
			if i >= l.body[0] && i < l.body[1] && !stated && !l.capped(toks) && !marked(f.Raw, toks[l.at].Line) {
				out = append(out, lint.Finding{Severity: lint.Warn, Line: t.Line + 1, Msg: msg})
				break
			}
		}
	}
	return out, nil
}

// callPosition: the token before a name makes it a call, not a declaration (`void subscribe(`).
func callPosition(prev javasrc.Token) bool {
	return prev.Kind == javasrc.TokPunct || prev.Text == "return"
}

// marked: the 0-based line holds a subscribe-bound comment, or the comment-only line above it does.
func marked(raw []string, line int) bool {
	if line < len(raw) && bound.MatchString(raw[line]) {
		return true
	}
	return line > 0 && line <= len(raw) && strings.HasPrefix(strings.TrimSpace(raw[line-1]), "//") && bound.MatchString(raw[line-1])
}
