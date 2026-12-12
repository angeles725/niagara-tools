// Package jobsubmitcallback is lint-job-submit-in-callback (issue #1268): a job submitted from a callback that fires often.
// Submitting a BJob is itself an action invoke on the job service (docSource baja javax/baja/job/BJobService.java:164-167),
// and a BSimpleJob runs run(Context) on a dedicated thread named from its slot path (BSimpleJob.java:48-52, :87-102; corpus
// B1238 §1238.8), so a submit from changed(), a timer action or a poll callback starts one thread per event. The Context of
// the submit decides who is checked: a null one is unchecked, and a real operator may be refused because the submit action
// asks admin invoke (inferred, B1238-G3). The kit says jobs are for work a person wants to watch (module-best-practices A11).
// toolbelt/lint-job-submit-in-callback.sh is the wrapper and its header is the user-facing contract; the guide is
// types/logic-authoring.md § BJob submission rule.
//
// A per-file rule over *.java, srcTest/ and a part's own test/ and build/ not entered, read as javasrc tokens. A row is a
// one-argument `.submit(` whose receiver is a job (scan.go: a `new <Job>(...)` expression, or a variable, field or
// parameter declared with a job type; a job type is BJob, BSimpleJob, BRunnableJob, a same-file subclass of those or any
// name ending in Job) inside a callback: changed, added or removed with a Property parameter; do<Name> when a
// Clock.schedule* call in the file names <name> as its action (third argument); doPing, ping, pingOk, pingFail, poll,
// pollOk, pollFail, readOk or readFail; or a method of the same class that a callback calls by its bare name (or
// this.name), to any depth. One row per submit call, at its line. A `// job-submit-ok: <reason>` comment line directly
// above the line of the submit waives it; a marker with no reason, a marker further up, one that trails code and a block
// comment do not.
//
// Limits: names only, no types are resolved (a ping() of another meaning is read as a callback); submit(null) is read like
// any submit (lint-driver-scaffold also WARNs that one); a service.submit(job, cx) call is not read.
package jobsubmitcallback

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-job-submit-in-callback"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-job-submit-in-callback.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

// marker is the waiver text of a comment: the word, a colon, then a reason.
var marker = regexp.MustCompile(`job-submit-ok:[ \t]+\S`)

const tail = ": one job thread per event; submit from an operator action, or coalesce and use a worker," +
	` or put "// job-submit-ok: <reason>" on the line above (types/logic-authoring.md § BJob submission rule)`

// Check reports each job submit( inside a callback, at the line of the call.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	back := callbacks(toks, decls)
	if len(back) == 0 {
		return nil, nil
	}
	jobs := newJobs(toks)
	var out []lint.Finding
	seen := map[int]bool{} // an anonymous class's method is inside its enclosing body: one row per submit
	for i, d := range decls {
		via, ok := back[i]
		if !ok {
			continue
		}
		body := toks[d.Body[0]:d.Body[1]]
		for k := range body {
			line := body[k].Line
			if !jobs.submit(body, k) || seen[body[k].Line] {
				continue
			}
			seen[line] = true
			if !linescan.WaivedAbove(f, line, marker, false) {
				out = append(out, lint.Finding{Line: line + 1, Msg: d.Class + "." + d.Name + "() submits a job from " + via + tail})
			}
		}
	}
	return out, nil
}
