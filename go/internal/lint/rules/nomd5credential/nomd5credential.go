// Package nomd5credential is the lint-no-md5-credential-digest rule: MessageDigest.getInstance("MD5") in a
// file that also holds a credential context (MD5 must not hash credentials). Port of the check in
// toolbelt/lint-no-md5-credential-digest.sh (the wrapper keeps the user-facing contract and its header
// documents the rule and its mutation pins).
package nomd5credential

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-no-md5-credential-digest"

// Spec registers the rule with the argument contract of toolbelt/lint-no-md5-credential-digest.sh.
func Spec() lint.Spec {
	return lint.Spec{
		Rule:   rule{},
		Mode:   lint.First,
		Usage:  "usage: lint-no-md5-credential-digest.sh [--strict] <src-root>",
		Select: lint.Selection{Names: []string{"*.java"}},
		// Reason: bash used awk_lint_strip_run (awk_lint_list), which scans the partial list (env line, rows, exit 3).
		ContinueOnWalkError: true,
	}
}

// credential is the text of a credential context, lower-cased. password and credential match inside a word
// (BPassword, setPasswordHash, credentials); pin is a whole word, so "mapping", "shipping" and "pinned" are not.
var credential = []string{"password", "credential"}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

// Check, over the tokens of the comment-blanked source (literal text kept, since both the "MD5" argument and a
// "password" slot name live in literals): a file that calls an MD5 digest (MessageDigest.getInstance with an "MD5"
// first argument, or a DigestUtils md5 method) and holds a credential word anywhere reports its first MD5 line.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	at := md5Line(toks)
	if at == 0 || !hasCredential(toks) {
		return nil, nil
	}
	return []lint.Finding{{Line: at, Msg: linescan.Trimmed(f.Raw[at-1])}}, nil
}

// md5Line is the 1-based line of the first MD5 digest call, or 0.
func md5Line(toks []javasrc.Token) int {
	for k := 0; k+3 < len(toks); k++ {
		if toks[k+1].Text != "." {
			continue
		}
		// ASCII case folding, as the bash grep -i matched: the algorithm and the class and method names.
		class, name := lower(toks[k].Text), lower(toks[k+2].Text)
		switch {
		case class == "messagedigest" && name == "getinstance" && toks[k+3].Text == "(":
			if k+4 < len(toks) && toks[k+4].Kind == javasrc.TokLiteral && algo(toks[k+4].Text) == "md5" {
				return toks[k].Line + 1
			}
		case class == "digestutils" && strings.Contains(name, "md5"):
			return toks[k].Line + 1
		}
	}
	return 0
}

// algo is a string literal's text without its quotes, spaces and case: "MD5" -> md5.
func algo(lit string) string {
	return lower(strings.TrimSpace(strings.Trim(lit, `"`)))
}

// hasCredential: an identifier or a literal holds a credential word.
func hasCredential(toks []javasrc.Token) bool {
	for _, t := range toks {
		if t.Kind != javasrc.TokIdent && t.Kind != javasrc.TokLiteral {
			continue
		}
		for _, w := range words(t.Text) {
			if w == "pin" || w == "pins" {
				return true
			}
			for _, c := range credential {
				if strings.Contains(w, c) {
					return true
				}
			}
		}
	}
	return false
}

// lower folds ASCII letters only, as grep -i does in the C locale (strings.ToLower would also fold
// non-ASCII letters).
func lower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}
