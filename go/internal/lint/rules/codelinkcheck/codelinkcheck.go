// Package codelinkcheck is lint-code-link-check (issue #1253): a link added in code that nothing validates. A link made in
// Workbench is checked (LinkCheck refuses a second link into a writable's priority input, a type mismatch and a read-only
// target); linkTo and add(name, new BLink(...)) never call checkLink, so the same link is accepted from code, and fan-in
// with no arbiter holds the value of the last source that changed (docSource baja javax/baja/sys/BComponent.java:1580,
// :1767; LinkCheck.java:425; live lab station 4.14.0.162, 2026-11-30: the checked route refused a second link into in10,
// "Target property is already linked"; corpus B1468 §1468.1, module-best-practices F10). toolbelt/lint-code-link-check.sh is
// the wrapper and its header is the user-facing contract; the guide is types/logic.md § Link lifecycle.
//
// A per-file rule over *.java, srcTest/ and a part's own test/ and build/ not entered, read as javasrc tokens (a comment,
// a Javadoc and a string never match). A -wb part is not read: Workbench code uses linkTo to wire widget events, not
// station links. A method or constructor body (a lambda or anonymous class inside it included) is a row when it has a
// trigger, `.linkTo(` with three or four arguments (the BComponent forms) or `new BLink(` (also qualified), and no
// `checkLink(` call; the row is at the first trigger. A `// link-check-ok: <reason>` comment line directly above the
// method (annotation lines between are read past) waives it; a marker with no reason, a marker further up and one that
// trails code do not.
//
// Limits: one method body, no data flow into helpers (a helper that checks is invisible, so the check goes in the method
// that links, or the method is waived); field initializers and initializer blocks are not read; checkLink( is not
// required to be followed by an isValid() test.
package codelinkcheck

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-code-link-check"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-code-link-check.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

// wbPart is a path inside a -wb part: Workbench client code, where linkTo wires widget events.
var wbPart = regexp.MustCompile(`(^|/)[^/]+-wb/`)

// marker is the waiver text of a comment: the word, a colon, then a reason.
var marker = regexp.MustCompile(`link-check-ok:[ \t]+\S`)

const tail = ": a link added in code is not validated; call target.checkLink(source, sourceSlot, targetSlot, cx) and require isValid()," +
	` or put "// link-check-ok: <reason>" above the method (types/logic.md § Link lifecycle)`

// Check reports each method that adds a link in code and never calls checkLink(, at its first trigger.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	if wbPart.MatchString(f.Path) {
		return nil, nil
	}
	toks := javasrc.Tokens(f.Stripped())
	var out []lint.Finding
	seen := map[int]bool{} // trigger lines already reported: an anonymous class's method is inside its enclosing body
	for _, d := range javasrc.Decls(toks) {
		body := toks[d.Body[0]:d.Body[1]]
		what, line, ok := trigger(body)
		if !ok || checks(body) || seen[line] || linescan.WaivedAbove(f, d.Line, marker, true) {
			continue
		}
		seen[line] = true
		out = append(out, lint.Finding{Line: line, Msg: d.Class + "." + d.Name + "() adds a link in code with " + what +
			" and never calls checkLink(...)" + tail})
	}
	return out, nil
}

// trigger is the first call in body that adds a link: what is how the row names it and line its 1-based line.
func trigger(body []javasrc.Token) (what string, line int, ok bool) {
	for k, t := range body {
		if t.Kind != javasrc.TokIdent || k+1 >= len(body) || body[k+1].Text != "(" {
			continue
		}
		switch {
		case t.Text == "linkTo" && k > 0 && body[k-1].Text == ".":
			if n := linescan.Args(body, k+1); n == 3 || n == 4 {
				return "linkTo(...)", t.Line + 1, true
			}
		case t.Text == "BLink" && newBefore(body, k):
			return "new BLink(...)", t.Line + 1, true
		}
	}
	return "", 0, false
}

// newBefore: the name at k is the type of a `new`, plain or qualified (`new javax.baja.sys.BLink(`).
func newBefore(body []javasrc.Token, k int) bool {
	for k >= 2 && body[k-1].Text == "." && body[k-2].Kind == javasrc.TokIdent {
		k -= 2
	}
	return k >= 1 && body[k-1].Text == "new"
}

// checks reports whether body calls checkLink(.
func checks(body []javasrc.Token) bool {
	for k, t := range body {
		if t.Text == "checkLink" && k+1 < len(body) && body[k+1].Text == "(" {
			return true
		}
	}
	return false
}
