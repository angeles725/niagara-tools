// Package bajascriptcalls is lint-bajascript-calls (issue #1261): the BajaScript call forms that cannot work or are
// deprecated. Complex.set takes one object literal, {slot, value}, and the value must be a baja value (niagara-help
// devguide-clean/jsdoc/bajaScript-ux/baja.Complex.txt:1071-1104; bajaScript Complex.js:663-667, :710): p.set(23.5) leaves slot
// and value undefined on every version, and the error surfaces as "Cannot read properties of undefined (reading 'getName')"
// (validation is off on a production station, Complex.js:385-392, sys.js:1237), which a module can mistake for a platform
// defect and hide behind a fallback (block 171 §171.2). ok and fail are "(Deprecated: use Promise)", baja.lex is deprecated
// for the lex module, getValueOf for encodeToString or a typed getter (4.15). toolbelt/lint-bajascript-calls.sh is the wrapper
// and its header is the user-facing contract; the guide is types/frontend-standard.md § BajaScript call forms.
//
// A per-file rule over *.js (*.min.js, build, node_modules, vendor and dist not read), read as jssrc tokens: a comment, a
// string and a regex never match. Only a file that is BajaScript is read: it names baja (a name that is not a property, or a
// module id baja!, baja/ or bajaScript). Rows, one per call, at its line: (a) .set( with one argument that is not an object
// literal, on a receiver that is a parameter of a function given to then( or as an ok: callback, a variable initialised from
// an expression that names baja, or a name the file never declares; (b) an object literal given to .set( or .invoke( with a
// slot key and a value key whose value is a number or a string literal; (c) an ok: or fail: key in an object literal given to
// set, invoke, get, resolve, loadSlots, subscribe, unsubscribe, unsubscribeAll or serverSideCall; (d) baja.lex(; (e)
// .getValueOf(. A `// bajascript-ok: <reason>` comment line directly above waives a row; a marker with no reason, one further up
// and one that trails code do not.
//
// Limits: no type inference on the receiver beyond the file; a callback bound to a name first is not followed.
package bajascriptcalls

import (
	"sort"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/jssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-bajascript-calls"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:          rule{},
		Mode:          lint.One,
		Usage:         "usage: lint-bajascript-calls.sh [--strict] <src-root>",
		Select:        lint.Selection{Names: []string{"*.js"}, Except: []string{"*.min.js"}, Prune: []string{"build", "node_modules", "vendor", "dist"}},
		EmptyOK:       true, // a -ux part with no script has nothing to check, and report-module runs the rule on every -ux part
		OptionalInAll: true, // a -rt root has no *.js
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

// Check reports each unwaived row of a BajaScript file.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := jssrc.Tokens(f.Raw)
	if !isBaja(toks) {
		return nil, nil
	}
	s := &scan{toks: toks, match: jssrc.Match(toks)}
	s.binds = jssrc.Bindings(toks, s.match)
	var out []lint.Finding
	for _, r := range s.rows() {
		if !waived(f.Raw, toks[r.at].Line) {
			out = append(out, lint.Finding{Line: toks[r.at].Line + 1, Msg: r.msg + tail})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out, nil
}
