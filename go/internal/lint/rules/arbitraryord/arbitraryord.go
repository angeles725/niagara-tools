// Package arbitraryord is the lint-arbitrary-ord rule: BOrd.make(<lowercase identifier>), an ORD resolved
// from a variable that may hold client input, unless a `// lint-arbitrary-ord: reviewed <reason>` marker
// sits on the line or on the comment line above. Port of the awk in toolbelt/lint-arbitrary-ord.sh (the
// wrapper keeps the user-facing contract; its header documents the rule and its mutation pins).
package arbitraryord

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-arbitrary-ord"

// Spec registers the rule with the argument contract of toolbelt/lint-arbitrary-ord.sh: advisory WARN
// rows, exit 0 (3 on a usage or env error).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:     rule{},
		NoStrict: true,
		Usage:    "usage: lint-arbitrary-ord.sh <src-root>",
		Select:   lint.Selection{Names: []string{"*.java"}},
		// Reason: bash used awk_lint_list + awk_lint_each, which scan the partial list (env line, rows, exit 3)
		// and word an unreadable file "<lint>: cannot scan <path>: <reason>".
		ContinueOnWalkError: true,
		ShortScanError:      true,
		EmptyError:          lint.EmptyRow{Msg: "no files to scan (K20: wrong path or empty scaffold)"},
	}
}

var (
	withReason  = regexp.MustCompile(`lint-arbitrary-ord:[[:space:]]*reviewed[[:space:]]+[^[:space:]]`)
	marker      = regexp.MustCompile(`lint-arbitrary-ord:[[:space:]]*reviewed`)
	commentLine = regexp.MustCompile(`^[[:space:]]*//`)
	variable    = regexp.MustCompile(`^[a-z][A-Za-z0-9_]*$`)
)

// requestReads are the methods that hand a servlet what the client sent.
var requestReads = map[string]bool{"getParameter": true, "getParameterValues": true, "getParameterMap": true,
	"getHeader": true, "getQueryString": true, "getPathInfo": true, "getRequestURI": true, "getRequestURL": true}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

// Check reports each line with a BOrd.make call (read as tokens of linescan.Plain, so a comment or a literal is no
// call and a line break or a static import changes nothing) on a lowercase variable or on a request read: "BOrd.make
// from a variable", or "reviewed marker without a reason" when a // comment of the call's lines
// (javasrc.LineCommentAt), or else the // comment line right above, carries a bare marker. A marker with a reason
// suppresses the row, and so does a proof that the variable is not client-chosen (proven).
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	var out []lint.Finding
	toks := javasrc.Tokens(linescan.Plain(f))
	reported := -1
	for k := 0; k+3 < len(toks); k++ {
		i := toks[k].Line
		if i == reported || toks[k].Text != "BOrd" || toks[k+1].Text != "." || toks[k+2].Text != "make" || toks[k+3].Text != "(" {
			continue
		}
		v, ok := clientOrd(toks, k+3)
		if !ok {
			continue
		}
		msg := "BOrd.make from a variable: "
		switch waiver(f, i, toks[min(linescan.CloseParen(toks, k+3), len(toks)-1)].Line) {
		case "reason":
			continue
		case "bare":
			msg = "reviewed marker without a reason (add one): "
		case "":
			if v != "" && proven(f, i, v) {
				continue
			}
		}
		reported = i
		out = append(out, lint.Finding{Line: i + 1, Msg: msg + linescan.Source(f.Raw[i])})
	}
	return out, nil
}

// clientOrd reports whether the call whose ( is at open may resolve what a client chose: its one argument is a
// lowercase variable (returned as v), or an argument reads the request (v "").
func clientOrd(toks []javasrc.Token, open int) (v string, ok bool) {
	args := linescan.ArgRanges(toks, open)
	if len(args) == 1 && args[0][1]-args[0][0] == 1 && variable.MatchString(toks[args[0][0]].Text) {
		return toks[args[0][0]].Text, true
	}
	end := min(linescan.CloseParen(toks, open), len(toks)-1)
	for j := open + 2; j < end; j++ {
		if requestReads[toks[j].Text] && toks[j-1].Text == "." && toks[j+1].Text == "(" {
			return "", true
		}
	}
	return "", false
}

// waiver is the marker state of the call on the 0-based lines from..to: a comment on one of them, else a comment
// line right above.
func waiver(f *javasrc.File, from, to int) string {
	for i := from; i <= to && i < len(f.Raw); i++ {
		if at := javasrc.LineCommentAt(f.Raw[i]); at >= 0 {
			if st := state(f.Raw[i][at:]); st != "" {
				return st
			}
		}
	}
	if from > 0 && commentLine.MatchString(f.Raw[from-1]) {
		return state(f.Raw[from-1])
	}
	return ""
}

// proven reports whether the call on 0-based line i provably resolves no client-chosen ord (kit #459):
// a constant prefix whose client part is traversal-guarded earlier in the method, or a value whose every
// origin is a BAlarmRecord's getSource().
func proven(f *javasrc.File, i int, v string) bool {
	t, ok := at(f, i)
	return ok && (t.prefixedAndGuarded(v) || t.fromAlarmSource(v, 0))
}

// state is the awk marker_state: "reason", "bare" (a marker with nothing after it) or "" (no marker).
func state(text string) string {
	switch {
	case withReason.MatchString(text):
		return "reason"
	case marker.MatchString(text):
		return "bare"
	}
	return ""
}
