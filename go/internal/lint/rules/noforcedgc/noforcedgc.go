// Package noforcedgc is lint-no-forced-gc (issue #1326): a call that forces a full garbage collection in module main
// source, System.gc(), Runtime.getRuntime().gc() or Runtime.gc(). A forced full collection pauses every thread of the
// JVM, so on a single-core controller it stops the engine for as long as the pause lasts; the platform forces
// collections itself in a few named places (types/diagnostics.md § Forced garbage collection) and module code that
// does it adds to them. toolbelt/lint-no-forced-gc.sh is the wrapper and its header is the user-facing contract.
//
// A per-file rule over *.java, srcTest/ and a part's own test/ and build/ not entered. A call is matched over the
// code (linescan.Code: no comment, Javadoc or literal text) joined across lines, once per line, at the line where
// the call starts. A `// gc-ok: <reason>` comment on the line directly above, a line holding nothing else, waives the
// call; a marker with no reason, a marker further up and one that trails code do not.
package noforcedgc

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-no-forced-gc"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-no-forced-gc.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

// call is a forced-collection call as a statement: whitespace (newlines included) may sit around each dot and
// bracket, and System / Runtime start a whole word (never MySystem). Runtime.gc is not valid Java (gc is an instance
// method) but is the form the issue names.
var call = regexp.MustCompile(`\b(?:(System\s*\.\s*gc)|(Runtime\s*\.\s*getRuntime\s*\(\s*\)\s*\.\s*gc)|(Runtime\s*\.\s*gc))\s*\(\s*\)`)

// forms is the name a row gives each alternative of call, in group order.
var forms = [...]string{"System.gc()", "Runtime.getRuntime().gc()", "Runtime.gc()"}

// marker is the waiver text of a comment: the word, a colon, then a reason.
var marker = regexp.MustCompile(`gc-ok:[ \t]+\S`)

const msg = " forces a full collection that pauses every JVM thread, the engine of a single-core controller included:" +
	` drop it, or put "// gc-ok: <reason>" on the line above (types/diagnostics.md § Forced garbage collection)`

// Check reports every line where a forced-collection call starts and that no marker waives, once per line.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	code := strings.Join(linescan.Code(f), "\n")
	var out []lint.Finding
	line, from, last := 1, 0, 0
	for _, m := range call.FindAllStringSubmatchIndex(code, -1) {
		line += strings.Count(code[from:m[0]], "\n")
		from = m[0]
		if line == last || waived(f, line) {
			continue
		}
		last = line
		for g := range forms {
			if m[2+2*g] >= 0 {
				out = append(out, lint.Finding{Line: line, Msg: forms[g] + msg})
				break
			}
		}
	}
	return out, nil
}

// waived: the line above 1-based line holds only a // comment, and that comment carries a marker with a reason. The
// comment-only test reads the stripped line, so a line inside a text block never counts.
func waived(f *javasrc.File, line int) bool {
	if line < 2 {
		return false
	}
	above := strings.TrimSpace(f.Raw[line-2])
	return strings.HasPrefix(above, "//") && strings.TrimSpace(f.Stripped()[line-2]) == "" && marker.MatchString(above)
}
