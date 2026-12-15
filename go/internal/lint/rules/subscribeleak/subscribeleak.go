// Package subscribeleak is the lint-subscribe-without-unsubscribe rule: a receiver whose `.subscribe(` call is
// never paired with an unsubscribe of the same receiver in the file (a Subscriber leak). Port of the check in
// toolbelt/lint-subscribe-without-unsubscribe.sh (the wrapper keeps the user-facing contract and its header
// documents the rule and its mutation pins).
package subscribeleak

import (
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-subscribe-without-unsubscribe"

// Spec registers the rule with the argument contract of toolbelt/lint-subscribe-without-unsubscribe.sh.
func Spec() lint.Spec {
	return lint.Spec{
		Rule:   rule{},
		Mode:   lint.First,
		Usage:  "usage: lint-subscribe-without-unsubscribe.sh [--strict] <src-root>",
		Select: lint.Selection{Names: []string{"*.java"}},
		// Reason: bash used awk_lint_strip_run (awk_lint_list), which scans the partial list (env line, rows, exit 3).
		ContinueOnWalkError: true,
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

// Check reports, per receiver, the first subscribe call that no unsubscribe or unsubscribeAll call of the same
// receiver pairs. The calls are read as javasrc tokens (comments blanked, a literal one token), so spacing, a line
// break around the dot, a commented unsubscribe or one in a string never matter. A receiver is the last name before
// the dot (`this.sub.subscribe(` and `sub.subscribe(` are one); a call with no receiver is the object itself.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	first := map[string]int{} // receiver -> index of its first subscribe token
	var order []string
	unsub := map[string]bool{}
	for k, t := range toks {
		if t.Kind != javasrc.TokIdent || k+1 >= len(toks) || toks[k+1].Text != "(" {
			continue
		}
		recv, ok := receiver(toks, k)
		switch {
		case !ok:
		case t.Text == "subscribe":
			if _, seen := first[recv]; !seen {
				first[recv] = k
				order = append(order, recv)
			}
		case t.Text == "unsubscribe" || t.Text == "unsubscribeAll":
			unsub[recv] = true
		}
	}
	var out []lint.Finding
	for _, r := range order {
		if !unsub[r] {
			line := toks[first[r]].Line + 1
			out = append(out, lint.Finding{Line: line, Msg: linescan.Trimmed(f.Raw[line-1])})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out, nil
}

// receiver is the receiver name of the call whose name token is toks[k]: the identifier before the dot, the called
// method's name plus "()" for a call on a call (getSub().subscribe), or "this" for a call with no dot. ok is false
// for a declaration (`void subscribe(`) and for any other form, which is not a call.
func receiver(toks []javasrc.Token, k int) (name string, ok bool) {
	if k == 0 {
		return "this", true
	}
	switch prev := toks[k-1]; {
	case prev.Text == ".":
		if k < 2 {
			return "", false
		}
		switch before := toks[k-2]; {
		case before.Kind == javasrc.TokIdent:
			return before.Text, true
		case before.Text == ")":
			return callName(toks, k-2) + "()", true
		}
		return "", false
	case prev.Kind == javasrc.TokPunct && strings.Contains(";{}(=,!", prev.Text):
		return "this", true
	}
	return "", false
}

// callName is the method name of the call whose closing parenthesis is toks[closeAt].
func callName(toks []javasrc.Token, closeAt int) string {
	for depth, k := 0, closeAt; k >= 0; k-- {
		switch toks[k].Text {
		case ")":
			depth++
		case "(":
			if depth--; depth == 0 {
				if k > 0 {
					return toks[k-1].Text
				}
				return ""
			}
		}
	}
	return ""
}
