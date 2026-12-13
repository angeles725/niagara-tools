// Package jobresultcap is lint-job-result-cap (issue #1328, corpus B1489 §1489.4 rows 2 and 3): a job that keeps one child per
// result with no bound. The JobService removes finished jobs of one type only when more than three exist and the oldest finished at
// least 10 minutes ago, and it sweeps only when another job is submitted (ServiceManager.java:37-38, :383-423), so the components a
// job added to itself stay in the heap for ten minutes or more; a BACnet discovery job adds one component per device or point to
// itself with no bound (BBacnetDiscoverDevicesJob.java:149). A discovery of a large network, or a job that mirrors a big table, can
// hold thousands of them. toolbelt/lint-job-result-cap.sh is the wrapper and its header is the user-facing contract; the guide is
// types/logic-authoring.md § Job results.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. A job class is one
// that extends BSimpleJob or BJob, or a class of the same file that extends one (the chain is followed within the file). A row is an
// add( on the job itself (no receiver, or this.) with two, three or five arguments inside the body of a for, while, do or forEach(,
// with no cap in the class and a loop that is not bounded. A cap is an identifier named like max, limit or cap (maxResults,
// MAX_RESULTS, resultLimit, RESULT_CAP: a constant or a slot) anywhere in the class, or a break or return under an if whose
// condition compares with a number. A loop is bounded when its condition (a classic for, a while) holds a number or an upper-case
// constant, or an enhanced for iterates an upper-case constant. `// job-cap-ok: <the bound>` on the line above the add waives
// it; a marker with no reason, a trailing one and one further up do not. One row per add, at its line.
//
// Limits: one class, no data flow: a cap in another class, a loop bounded by a variable that holds a small number, and an add
// through a helper method are not seen; a collection's add (another receiver) is not read.
package jobresultcap

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-job-result-cap"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-job-result-cap.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var marker = regexp.MustCompile(`job-cap-ok:[ \t]+\S`)

const tail = " keeps one child per result with no cap in the class: finished jobs of one type are swept only when another job is " +
	"submitted, more than three exist and the oldest finished 10 minutes ago, so a large result set stays in the heap -- add a cap " +
	"constant, a maxResults slot or a break on a count, or put \"// job-cap-ok: <the bound>\" on the line above " +
	"(types/logic-authoring.md § Job results)"

// Check reports each uncapped add( in a loop of a job class.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	classes := javasrc.Classes(toks)
	jobs := javasrc.Descendants(classes, "BSimpleJob", "BJob")
	var out []lint.Finding
	seen := map[int]bool{}
	for _, c := range classes {
		if !jobs[c.Name] || capped(toks, c.Body) {
			continue
		}
		for _, a := range addsInLoops(toks, c.Body) {
			if seen[a.at] || linescan.WaivedAbove(f, toks[a.at].Line, marker, false) {
				continue
			}
			seen[a.at] = true
			out = append(out, lint.Finding{Line: toks[a.at].Line + 1, Msg: "result-uncapped: " + a.call + " in a loop of the job " + c.Name + tail})
		}
	}
	return out, nil
}
