// Package spypage is lint-spy-page (issue #1290, corpus B1484 §1484.2, §1484.6 to §1484.8): three rows on code that publishes a spy page.
// SpyDir.add(name, child) is a map.put plus a list.add, so a second add of the same name leaves a duplicate in the index list, and a page
// object keeps its component alive; remove(name) exists (SpyDir.java:40-56), and two platform owners call it. In 4.14.0.162 SpyWriter's
// addCsrfToken, verifyNameAndCsrfToken and getNameWithoutCsrfToken are public statics and every state-changing stock page uses them; in
// 4.15.6.20 addCsrfToken throws UnsupportedOperationException("addCsrfToken deprecated"). A spy page is written on the Jetty request thread
// for a super user, so a state change from it has no operator permission check and no audit of the kind a component action has (a design
// reason, not a platform rule). toolbelt/lint-spy-page.sh is the wrapper and its header is the user-facing contract; the guide is
// types/observability.md § 2.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. Rows:
//   - spy-root-no-remove: a Spy.ROOT.add(<name>, ...) whose class has no Spy.ROOT.remove(<same name tokens>) in stopped(), serviceStopped() or a
//     same-class method they call;
//   - spy-csrf-helper: a call of addCsrfToken, verifyNameAndCsrfToken or getNameWithoutCsrfToken;
//   - spy-mutation: inside write(SpyWriter) of a class that extends Spy or SpyDir (or an anonymous Spy), or inside spy(SpyWriter), a call named
//     set<Upper>, .invoke(, .post(, System.gc(, Runtime.getRuntime().gc(, new FileWriter(, new FileOutputStream(, new RandomAccessFile( or
//     Files.write, newBufferedWriter, newOutputStream, delete, move, copy. add( and remove( are left out: too common on local lists.
//
// A `// spy-page-ok: <reason>` comment line directly above the line waives a row; a marker with no reason, one that trails code and one further
// up do not. The rows are judgement, so the rule is advisory.
//
// Limits: names only, no types are resolved; a name that is not the same token text in the add and the remove (a constant against its literal) is
// read as different; a page registered through a helper of another class is not seen.
package spypage

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-spy-page"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-spy-page.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var marker = regexp.MustCompile(`spy-page-ok:[ \t]+\S`)

const waive = ", or put \"// spy-page-ok: <reason>\" on the line above (types/observability.md § 2)"

// Check reports each spy page row of a file.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	var out []lint.Finding
	for _, r := range append(append(rootRows(toks, decls), csrfRows(toks)...), mutationRows(toks, decls)...) {
		if !waived(f, toks[r.at].Line) {
			out = append(out, lint.Finding{Line: toks[r.at].Line + 1, Msg: r.msg})
		}
	}
	return out, nil
}
