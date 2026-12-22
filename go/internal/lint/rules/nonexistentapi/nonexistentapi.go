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
// same-file subclass of BWorker when the file declares no postAsync method of its own. A getWorker().postAsync( row is a
// WARN instead when getWorker() is declared with another type, or is not declared and may be inherited from a superclass
// in another file: that type may declare postAsync. There is no waiver.
//
// Token rows such as `BJobs .`, `BICollection` and `BIList` are data (rules/*.tsv, issue #1576, apirules.go); the
// BWorker receiver check needs context and stays in code.
//
// Limits: one file, no data flow. A BWorker held in a field of another class, or returned by a helper, is not read.
package nonexistentapi

import (
	"fmt"
	"sort"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-nonexistent-api"

// Spec registers the rule: [--strict] [--] <src-root>, FAIL rows (exit 1 with or without --strict); a WARN fails only
// under --strict.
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
	worker = "postAsync( on a BWorker: BWorker declares no post or postAsync, only the abstract getWorker(); " +
		"enqueue on the Worker's todo queue, or declare your own method, or call the NDriver network's postAsync " +
		"(types/logic.md § Off-engine blocking I/O)"
	unjudged = "postAsync( on getWorker(), which %s: whether that type declares postAsync is not known from this " +
		"file (BWorker declares none): not judged (types/logic.md § Off-engine blocking I/O)"
)

// Check reports each BJobs. use and each postAsync call that has a BWorker as its receiver, at its line.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	classes := javasrc.Classes(toks)
	workers := javasrc.Descendants(classes, "BWorker")
	workers["BWorker"] = true
	own := false
	decls := javasrc.Decls(toks)
	for _, d := range decls {
		own = own || d.Name == "postAsync"
	}
	types := linescan.Declared(toks)
	rows, err := targetRows()
	if err != nil {
		return nil, err
	}
	out := matchRows(toks, rows)
	for k, t := range toks {
		if t.Kind != javasrc.TokIdent || k+1 >= len(toks) {
			continue
		}
		if t.Text == "postAsync" && toks[k+1].Text == "(" && viaWorker(toks, k, workers, types, own, classes) {
			row := lint.Finding{Line: t.Line + 1, Msg: worker}
			if k >= 2 && toks[k-2].Text == ")" { // getWorker().postAsync(
				if why := narrowed(k, decls, classes, workers, own); why != "" {
					row.Severity, row.Msg = lint.Warn, fmt.Sprintf(unjudged, why)
				}
			}
			out = append(out, row)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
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

// narrowed says why getWorker() at token k may return more than a Worker, "" when it cannot: the file declares it with
// another type, or does not declare it and a class around k extends one declared elsewhere (BRdbms.getWorker() returns
// BRdbmsWorker, which has its own postAsync).
func narrowed(k int, decls []javasrc.Decl, classes []javasrc.Class, workers map[string]bool, own bool) string {
	declared := false
	for _, d := range decls {
		if d.Name != "getWorker" || len(d.Params) > 0 || d.Anonymous {
			continue
		}
		declared = true
		if r := d.Result; r != "Worker" && (own && r != "BWorker" || !workers[r]) {
			return "returns " + r + " here"
		}
	}
	if declared {
		return ""
	}
	parent := map[string]string{}
	for _, c := range classes {
		parent[c.Name] = c.Extends
	}
	for _, c := range classes {
		if k < c.Body[0] || k >= c.Body[1] {
			continue
		}
		up := c.Extends
		for range classes {
			if next, here := parent[up]; here {
				up = next
			}
		}
		if _, here := parent[up]; !here && up != "" && up != "BWorker" {
			return "is not declared here and may be narrowed by " + up
		}
	}
	return ""
}
