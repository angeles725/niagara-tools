// Package servletwriteguard is the lint-servlet-write-guards rule: the write guards of a servlet's write
// path that lint-servlet does not read (retro 2026-11-10-mcpn4-history-batch-tools Δ6). Over web code only
// (a file naming BWebServlet, HttpServlet, WebOp or HttpServletRequest):
//
//   - self-permission (FAIL): a permission read off the servlet itself (getPermissionsFor(this),
//     this.getPermissions(cx), super.getPermissions(cx), an unqualified getPermissions(cx)) or off the user
//     itself (user.getPermissionsFor(user), getPermissionsFor(cx.getUser()), user.getPermissions(cx)), also
//     through a local of the method bound to either (BUser x, x = op.getUser(), x = this; alias.go): none is
//     the caller's permission on the written target (BIProtected.getPermissions(cx) = cx.getUser().getPermissionsFor(this)).
//   - no-target-permission (WARN): a component write (scope.go: not a JDBC setInt, a List.set, a Map.remove)
//     with no check of the written receiver that stops the request first in the same method (gate.go,
//     checks.go, object.go, names.go); a requireTargetWrite declared in the file counts only when it cannot allow without checking
//     its first parameter (helper.go); a canWrite() asked of an OrdTarget resolved with no Context counts for
//     nothing (the target answers true with no user, issue #1257). lint-servlet auth reads the same writes.
//   - no-csrf (WARN): a BWebServlet that writes and calls no verifyCsrfToken( (nor names CsrfProtectedFilter,
//     and has no X-Requested-With guard, which lint-servlet csrf-xrw-only reports, and names no dispatch class of
//     its directory that does: dispatch.go), once per file at the class line.
//
// The toolbelt/lint-servlet-write-guards.sh header is the user-facing contract. Mutation pins of the golden
// cases (testdata/): dropping `this` from selfPermission or the user-receiver pattern (truth-self-permission),
// dropping `super` or the aliases (truth-self-alias), matching a check to any receiver or trusting a declared
// helper by name (truth-target-receiver), not deferring to X-Requested-With or accepting a csrfToken name
// (truth-no-csrf), reading non-web code (truth-scope), the numeric first argument, the argument count, the plain
// receiver types, the mixed-declaration exclusion or invoke (truth-write-scope) and the dispatch class
// (truth-dispatch-csrf) each turn a case red.
package servletwriteguard

import (
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/ordtargetcontext"
)

// ID is the lint name.
const ID = "lint-servlet-write-guards"

// Spec registers the rule with the argument contract of toolbelt/lint-servlet-write-guards.sh.
func Spec() lint.Spec {
	return lint.Spec{
		Tree:   rule{},
		Usage:  "usage: lint-servlet-write-guards.sh [--strict] <src-root>",
		Select: lint.Selection{Names: []string{"*.java"}},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

// CheckTree checks each file in walk order; the files are read together only for the dispatch classes
// that check the CSRF token for a servlet of their directory (dispatch.go).
func (rule) CheckTree(files []*javasrc.File) ([]lint.Finding, error) {
	csrf, helpers := csrfTypes(files), calledHelpers(files)
	var out []lint.Finding
	for _, f := range files {
		for _, fd := range checkFile(f, csrf[filepath.Dir(f.Path)], helpers[f.Path]) {
			fd.Path = f.Path
			out = append(out, fd)
		}
	}
	return out, nil
}

// checkFile is the findings of one file; csrfDispatch are the types of its directory that check the token;
// helper marks a non-web file that a web file of its directory names (helperclass.go): only its self rows.
func checkFile(f *javasrc.File, csrfDispatch map[string]bool, helper bool) []lint.Finding {
	code := f.Stripped()                         // comments blanked, literals kept
	lines, _ := javasrc.BlankLiterals(code, nil) // literal contents blanked too: the code shapes
	isWeb := anyLine(lines, webLine)
	if !isWeb && !helper {
		return nil
	}
	methods := f.Methods()
	al := aliasesByLine(methods, lines)
	out := selfRows(lines, al)
	if !isWeb {
		return out
	}
	writes := Writes(f)
	out = append(out, unguardedWrites(writes)...)
	if row, ok := noCsrf(code, lines, len(writes) > 0, csrfDispatch); ok {
		out = append(out, row)
	}
	return out
}

// unguardedWrites is one no-target-permission row per line with a write that no check of its target covers.
func unguardedWrites(writes []Write) []lint.Finding {
	var out []lint.Finding
	seen := map[int]bool{}
	for _, w := range writes {
		if !w.Target && !seen[w.Line] {
			seen[w.Line] = true
			out = append(out, lint.Finding{Check: "no-target-permission", Line: w.Line, Msg: msgNoCheck})
		}
	}
	return out
}

// contextless is the 1-based lines whose target test asks an OrdTarget resolved with no Context (lint-ord-target-context row
// 1): the target answers true with no user, so the test is no target check.
func contextless(toks []javasrc.Token, decls []javasrc.Decl) map[int]bool {
	out := map[int]bool{}
	for _, h := range ordtargetcontext.Hits(toks, decls) {
		out[h.Line+1] = true
	}
	return out
}

// noCsrf is the no-csrf row: a BWebServlet file with a write and no CSRF check, at its `extends` line.
func noCsrf(code, lines []string, writes bool, csrfDispatch map[string]bool) (lint.Finding, bool) {
	if anyLine(lines, csrfCall.MatchString) || anyLine(code, xrw.MatchString) || !writes ||
		namesAny(lines, csrfDispatch) {
		return lint.Finding{}, false
	}
	// The header is read as one text: `extends` and BWebServlet may sit on different lines (retro
	// wymx-planta3-module Δ3); the row is at the line of `extends`.
	text := strings.Join(lines, "\n")
	if loc := bwebServlet.FindStringIndex(text); loc != nil {
		return lint.Finding{Check: "no-csrf", Line: 1 + strings.Count(text[:loc[0]], "\n"), Msg: msgNoCsrf}, true
	}
	return lint.Finding{}, false
}

// webLine is web.MatchString, not run on a line that holds none of web's names: it backtracks over the whole line.
func webLine(ln string) bool {
	return (strings.Contains(ln, "Servlet") || strings.Contains(ln, "WebOp")) && web.MatchString(ln)
}

// anyLine reports whether some line matches.
func anyLine(lines []string, match func(string) bool) bool {
	for _, ln := range lines {
		if match(ln) {
			return true
		}
	}
	return false
}
