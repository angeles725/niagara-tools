// Package tagshotpath is lint-tags-hot-path (issue #1325, corpus B1488 §1488.2 and §1488.3): a tag read in a hot callback. A tag test is
// a slot lookup and then the implied path; each call builds a new SmartTagSet, ImpliedTags and ComponentTags and re-reads the service
// status (BComponent.java:101-153; GetTagExpression.java:63-71), and a miss runs ComponentRelations.getAll over every property and every
// inbound relation (ComponentRelations.java:121-168). In changed(), a timer callback or a loop that cost is paid on every event. No timing
// was taken (gap B1488-G1), so the rule is advisory. toolbelt/lint-tags-hot-path.sh is the wrapper and its header is the user-facing
// contract; the guide is types/logic.md § Ship a tag dictionary.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. A row is a call of
// .tags().get(, .tags().contains( or .relations() (a receiver is required) inside: changed, added or removed with a Property parameter,
// the do<Name> handler of an action a Clock.schedule* call names, a poll or ping callback, or a same-class method one of them calls
// (linescan.Callbacks, shared with lint-job-submit-in-callback); or the body of a for, while, do or forEach( loop in any method but a
// lifecycle one (started, stopped, atSteadyState, serviceStarted, loaded: a pass at start is the advice). A `// tags-hot-path-ok:
// <reason>` comment line directly above waives a row; a marker with no reason, a trailing one and one further up do not.
//
// Limits: names only, no types are resolved (a tags() of another class is read as the tag API); a read through a helper of another
// class is not seen.
package tagshotpath

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-tags-hot-path"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-tags-hot-path.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var marker = regexp.MustCompile(`tags-hot-path-ok:[ \t]+\S`)

const tail = ": each call builds a new SmartTagSet, ImpliedTags and ComponentTags and re-reads the service status, and a miss runs " +
	"ComponentRelations.getAll over every property and every inbound relation (BComponent.java:101-153, ComponentRelations.java:121-168) " +
	"-- read a slot instead, or cache the answer at start, or put \"// tags-hot-path-ok: <reason>\" on the line above " +
	"(types/logic.md § Ship a tag dictionary)"

var lifecycle = map[string]bool{"started": true, "stopped": true, "atSteadyState": true, "serviceStarted": true, "loaded": true}

// Check reports each tag read in a callback or a loop body.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	reads := tagReads(toks)
	if len(reads) == 0 {
		return nil, nil
	}
	decls := javasrc.Decls(toks)
	back := linescan.Callbacks(toks, decls)
	var out []lint.Finding
	for _, r := range reads {
		where := ""
		if i, ok := linescan.Enclosing(decls, r.at); ok {
			if back[i] != "" {
				where = back[i]
			} else if !lifecycle[decls[i].Name] && inLoop(toks, decls[i], r.at) {
				where = "a loop body of " + decls[i].Class + "." + decls[i].Name + "()"
			}
		}
		if where != "" && !linescan.WaivedAbove(f, toks[r.at].Line, marker, false) {
			out = append(out, lint.Finding{Line: toks[r.at].Line + 1, Msg: "tags-hot-path: " + r.call + " in " + where + tail})
		}
	}
	return out, nil
}
