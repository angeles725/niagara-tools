// Package bqlconcat is the lint-bql-string-concat rule: a statement that builds a bql: or neql: ORD or a
// BqlQuery.make(...) by string concatenation or String.format (an injection risk; BQL has no parameterized query).
// Port of the awk in toolbelt/lint-bql-string-concat.sh (the wrapper keeps the user-facing contract and its
// header documents the rule and its mutation pins).
package bqlconcat

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-bql-string-concat"

// Spec registers the rule with the argument contract of toolbelt/lint-bql-string-concat.sh.
func Spec() lint.Spec {
	return lint.Spec{
		Rule:     rule{},
		NoStrict: true,
		Usage:    "usage: lint-bql-string-concat.sh <src-root>",
		Select:   lint.Selection{Names: []string{"*.java"}},
		// Reason: bash used awk_lint_list + awk_lint_each, which scan the partial list (env line, rows, exit 3).
		ContinueOnWalkError: true,
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

// Check reports each statement that builds a query from a value: it holds a query (a bql: or neql: literal, or a
// BqlQuery.make( call) and it concatenates a literal or formats with String.format. The statement is read whole, as
// tokens of linescan.Plain, so a comment is no code, a line break changes nothing and a static import counts. A
// statement whose every concatenated or formatted value is provably a number or a boolean is not an injection and
// is clean. A row is at each line that holds a query literal (with none, each BqlQuery.make line).
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	var out []lint.Finding
	toks := javasrc.Tokens(linescan.Plain(f))
	decls := javasrc.Decls(toks)
	reported := -1
	for from, to := 0, 0; from < len(toks); from = to {
		for to = from + 1; to < len(toks) && !ends(toks[to-1]); to++ {
		}
		lines := queryLines(toks[from:to])
		if len(lines) == 0 || !concatenates(toks, decls, from, to) && !formats(toks, decls, from, to) {
			continue
		}
		for _, i := range lines {
			if i > reported {
				reported = i
				out = append(out, lint.Finding{Line: i + 1, Msg: "bql concat: " + linescan.Source(f.Raw[i])})
			}
		}
	}
	return out, nil
}

// ends: t is the last token of a statement or of the header of a block.
func ends(t javasrc.Token) bool { return t.Text == ";" || t.Text == "{" || t.Text == "}" }

// queryLines are the 0-based lines of a statement's query literals, or else of its BqlQuery.make( calls.
func queryLines(stmt []javasrc.Token) []int {
	var literals, makes []int
	for k, t := range stmt {
		switch {
		case quoted(t) && (strings.Contains(t.Text, "bql:") || strings.Contains(t.Text, "neql:")):
			literals = append(literals, t.Line)
		case t.Text == "BqlQuery" && k+3 < len(stmt) && stmt[k+2].Text == "make" && stmt[k+3].Text == "(":
			makes = append(makes, t.Line)
		}
	}
	if len(literals) > 0 {
		return literals
	}
	return makes
}

func quoted(t javasrc.Token) bool {
	return t.Kind == javasrc.TokLiteral && strings.HasPrefix(t.Text, `"`)
}

// concatenates: toks[from:to] has a "+" next to a string literal, and a "+" that joins more than numbers.
func concatenates(toks []javasrc.Token, decls []javasrc.Decl, from, to int) bool {
	for k := from + 1; k+1 < to; k++ {
		if toks[k].Text == "+" && (quoted(toks[k-1]) || quoted(toks[k+1])) {
			return !numericOnly(toks, decls, from, to)
		}
	}
	return false
}

// formats: toks[from:to] has a String.format whose values are not all literals, numbers or numeric names.
func formats(toks []javasrc.Token, decls []javasrc.Decl, from, to int) bool {
	for k := from; k+3 < to; k++ {
		if toks[k].Text != "String" || toks[k+2].Text != "format" || toks[k+3].Text != "(" {
			continue
		}
		args := linescan.ArgRanges(toks, k+3)
		if len(args) > 1 && toks[args[0][0]].Text == "Locale" {
			args = args[1:]
		}
		for _, a := range args[min(1, len(args)):] {
			lo, hi, _ := scope(toks, decls, a[0])
			if a[1]-a[0] != 1 || !safe(toks, lo, hi, toks[a[0]], true) {
				return true
			}
		}
	}
	return false
}
