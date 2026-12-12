// Package edgeseed is lint-edge-seed (issue #1243): a boolean field that is the memory of an edge test and that no
// start callback seeds. A component that detects an edge with `x && !lastX` keeps lastX in a plain field, which starts
// false on every run; if the input is already true when the station starts, the first execution sees an edge that never
// happened: a counter counts, a one-shot fires, a command is sent. Tridium's own counter, one-shot and latch do this
// (kitControl BCounter.java:294-297, :352-359, :409-412, BOneShot.java:266-285, :354, BLatch.java:191-192): links
// propagate once at activation, before started(), and a control point first executes at descendantsStarted
// (baja EngineManager.java:74-90, BLink.java:448-452, control BControlPoint.java:523). Corpus B1478 §1478.3, tool
// proposal K2. toolbelt/lint-edge-seed.sh is the wrapper and its header is the user-facing contract; the guide is
// types/logic.md LC11.
//
// A per-file rule over *.java, srcTest/ and a part's own test/ and build/ not entered, read as javasrc tokens. Per named
// class: its boolean (and Boolean) instance fields; the methods changed, onExecute and execute of the class and the
// methods of the class they call by simple name (one hop); a field is a row when one of those bodies tests it as an edge
// memory (`x && !F` or `!F && x`: rising; `!x && F` or `F && !x`: falling; `x != F` or `F != x`: edge), assigns it
// somewhere in them, and no started(), descendantsStarted() or atSteadyState() of the class assigns it. One row per
// field, at its first edge test. A `// edge-ok: <reason>` comment line directly above the field or the edge test turns
// the row into an ADVISORY row that prints the reason.
package edgeseed

import (
	"regexp"
	"sort"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-edge-seed"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-edge-seed.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var (
	entries = map[string]bool{"changed": true, "onExecute": true, "execute": true}
	seeders = map[string]bool{"started": true, "descendantsStarted": true, "atSteadyState": true}
	marker  = regexp.MustCompile(`edge-ok:[ \t]+(\S.*)$`)
)

const (
	guide      = "(types/logic.md § LC11)"
	fixTail    = "; seed the field at start or state in the design that the edge is wanted " + guide
	effectFire = "after a restart with the input true this fires once"
	effectMiss = "after a restart with the input true the first falling edge is missed"
)

// found is the first edge test of a field.
type found struct {
	line   int // 0-based
	kind   string
	method string
}

// Check reports one row per unseeded edge-memory field of each class.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	var out []lint.Finding
	for _, c := range javasrc.Classes(toks) {
		fields := map[string]int{}
		var names []string
		for _, fl := range javasrc.Fields(toks, c.Body) {
			if !fl.Static && (fl.Type == "boolean" || fl.Type == "Boolean") {
				fields[fl.Name] = fl.Line
				names = append(names, fl.Name)
			}
		}
		if len(fields) == 0 {
			continue
		}
		var mine []javasrc.Decl
		for _, d := range decls {
			if d.Class == c.Name && !d.Anonymous {
				mine = append(mine, d)
			}
		}
		reach := reachable(toks, mine)
		seeded, assigned := map[string]bool{}, map[string]bool{}
		first := map[string]found{}
		for _, d := range mine {
			body := toks[d.Body[0]:d.Body[1]]
			if seeders[d.Name] {
				for _, n := range names {
					if assigns(body, n) {
						seeded[n] = true
					}
				}
			}
			if !reach[d.Name] {
				continue
			}
			for _, n := range names {
				if assigns(body, n) {
					assigned[n] = true
				}
				if _, ok := first[n]; !ok {
					if line, kind, ok := edgeTest(body, n); ok {
						first[n] = found{line, kind, d.Name}
					}
				}
			}
		}
		for _, n := range names {
			e, ok := first[n]
			if !ok || !assigned[n] || seeded[n] {
				continue
			}
			article := "a "
			if e.kind == "edge" {
				article = "an "
			}
			head := n + " is the memory of " + article + e.kind + " test in " + e.method + "()"
			if reason, ok := waiver(f, fields[n], e.line); ok {
				out = append(out, lint.Finding{Severity: lint.Advisory, Line: e.line + 1, Msg: "waived (" + reason + "): " + head + " " + guide})
				continue
			}
			effect := effectFire
			if e.kind == "falling-edge" {
				effect = effectMiss
			}
			out = append(out, lint.Finding{Line: e.line + 1, Msg: head + " and no started(), descendantsStarted() or atSteadyState() assigns it: " + effect + fixTail})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out, nil
}
