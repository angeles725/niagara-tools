// Package nonexistentapi is lint-nonexistent-api (issue #1558, corpus B1304 §1304.3): two names kit guides once taught
// that do not exist in Tridium's code, so a module written from them does not compile. javax.baja.job has no BJobs
// class (a job submits itself: `new BRunnableJob(...).submit(cx)`, BRunnableJob.java:41), and BWorker declares neither
// post nor postAsync, only the abstract getWorker() (BWorker.java:81; work goes through the Worker's todo queue).
// postAsync(Runnable) is real on BNNetwork and BNDevice (ndriver-rt BNNetwork.java:154) and on other driver networks,
// so the name alone is no finding: a row is a postAsync call on a BWorker. FAIL. toolbelt/lint-nonexistent-api.sh is
// the wrapper and its header is the user-facing contract; the guide is types/logic.md § Off-engine blocking I/O.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. Rows:
// `BJobs.` (a use of the class); `BWorker.postAsync(`; `<name>.postAsync(` where name is declared in the file with the
// type BWorker or a same-file subclass of it; `getWorker().postAsync(`; and a bare or this. `postAsync(` inside a
// same-file subclass of BWorker when the file declares no postAsync method of its own. There is no waiver.
//
// Limits: one file, no data flow. A BWorker held in a field of another class, or returned by a helper, is not read.
package nonexistentapi

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-nonexistent-api"

// Spec registers the rule: [--strict] [--] <src-root>, FAIL rows (exit 1 with or without --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-nonexistent-api.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Fail }

const (
	jobs = "BJobs. names a class that does not exist: javax.baja.job has no BJobs; submit with " +
		"`new BRunnableJob(() -> ...).submit(cx)`, or extend BSimpleJob and call `job.submit(cx)` " +
		"(types/logic-authoring.md § BJob submission rule)"
	worker = "postAsync( on a BWorker: BWorker declares no post or postAsync, only the abstract getWorker(); " +
		"enqueue on the Worker's todo queue, or declare your own method, or call the NDriver network's postAsync " +
		"(types/logic.md § Off-engine blocking I/O)"
)

// Check reports each BJobs. use and each postAsync call that has a BWorker as its receiver, at its line.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	classes := javasrc.Classes(toks)
	workers := javasrc.Descendants(classes, "BWorker")
	workers["BWorker"] = true
	own := false
	for _, d := range javasrc.Decls(toks) {
		own = own || d.Name == "postAsync"
	}
	types := linescan.Declared(toks)
	var out []lint.Finding
	for k, t := range toks {
		if t.Kind != javasrc.TokIdent || k+1 >= len(toks) {
			continue
		}
		switch {
		case t.Text == "BJobs" && toks[k+1].Text == ".":
			out = append(out, lint.Finding{Line: t.Line + 1, Msg: jobs})
		case t.Text == "postAsync" && toks[k+1].Text == "(" && viaWorker(toks, k, workers, types, own, classes):
			out = append(out, lint.Finding{Line: t.Line + 1, Msg: worker})
		}
	}
	return out, nil
}

// viaWorker: the postAsync name at k is called on a BWorker.
func viaWorker(toks []javasrc.Token, k int, workers map[string]bool, types map[string]string, own bool,
	classes []javasrc.Class) bool {
	if k >= 2 && toks[k-1].Text == "." {
		r := toks[k-2]
		switch {
		case r.Text == "this":
			return !own && inWorker(k, workers, classes)
		case r.Text == ")": // getWorker().postAsync(
			return k >= 5 && toks[k-3].Text == "(" && toks[k-4].Text == "getWorker" && toks[k-5].Text != "."
		}
		return r.Kind == javasrc.TokIdent && (workers[r.Text] || workers[types[r.Text]]) && !isMember(toks, k-2)
	}
	if k >= 1 && (toks[k-1].Kind == javasrc.TokIdent || toks[k-1].Text == ">") &&
		toks[k-1].Text != "return" && toks[k-1].Text != "new" {
		return false // a declaration: `IFuture postAsync(`
	}
	return !own && inWorker(k, workers, classes)
}

// isMember: the identifier at i is itself selected from something (`a.b.postAsync(`), which no type table covers.
func isMember(toks []javasrc.Token, i int) bool { return i > 0 && toks[i-1].Text == "." }

// inWorker: token k lies in the body of a same-file subclass of BWorker.
func inWorker(k int, workers map[string]bool, classes []javasrc.Class) bool {
	for _, c := range classes {
		if workers[c.Name] && c.Name != "BWorker" && k >= c.Body[0] && k < c.Body[1] {
			return true
		}
	}
	return false
}
