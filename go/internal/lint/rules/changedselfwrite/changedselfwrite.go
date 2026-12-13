// Package changedselfwrite is lint-changed-self-write (issue #1269): a changed() branch that writes back the property it
// tests. changed() runs on the stack of the set that caused it (ComponentSlotMap.java:705-712, :733-741), and a set of a
// value equal to the stored one returns before any callback (ComplexSlotMap.java:637), so a write-back of a different value
// calls changed() again, and again, until the stack overflows. A StackOverflowError is an Error: a catch (Exception) around
// the callback does not stop it and it reaches the code that made the first set (block 1114; module-best-practices §7 rule
// T3). Async actions exist to break such loops (devguide execution.txt:42). toolbelt/lint-changed-self-write.sh is the
// wrapper and its header is the user-facing contract; the guide is types/logic.md § changed() self-write.
//
// A per-file rule over *.java (srcTest/ and a part's test/ and build/ not entered), read as javasrc tokens. In each
// changed(Property p, ...) the branches `if (<cond>)` whose condition tests a property X (p == X, X == p, p.equals(X) or
// X.equals(p)) are read. A write in the branch is a call with no receiver (or this.) of set<Y>(...) (the generated setter)
// or of set, setDouble, setInt, ... whose first argument is the property Y; a bare-name call of a method of the same class
// is followed one level and reads the writes in that body, the row naming the helper. A write is guarded when an `if`
// before it in the branch (in the helper body, before it there) has a condition that names get<Y> or get(Y) and compares
// (==, !=, <, >, equals, abs, compareTo). A row is an unguarded write of X in the branch for X, or an unguarded write of Y
// in the branch for X when the branch for Y writes X unguarded too (two branches that write each other), at the line of the
// call. A `// self-write-ok: <reason>` comment line directly above that line waives it; a marker with no reason, one further
// up and one that trails code do not.
//
// Limits: names only, no types are resolved; a write through a helper of another class, two components that write each
// other and a write after a guard that does not name the written property are not read.
package changedselfwrite

import (
	"regexp"
	"sort"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-changed-self-write"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-changed-self-write.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var marker = regexp.MustCompile(`self-write-ok:[ \t]+\S`)

const tail = ": changed() runs on the stack of the set that wrote it, so an unguarded write that reaches this branch again calls " +
	"changed() until the stack overflows (an Error: catch (Exception) does not stop it); compare with the current value first, " +
	`or put "// self-write-ok: <reason>" on the line above (types/logic.md § changed() self-write)`

// Check reports each unguarded self-write or write-back cycle in a changed() branch, at the line of the write.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	var out []lint.Finding
	for _, d := range decls {
		p := propertyParam(toks, d)
		if d.Name != "changed" || p == "" {
			continue
		}
		bs := branches(toks, d.Body, p)
		for i := range bs {
			bs[i].ws = writes(toks, decls, d.Class, bs[i].rng)
		}
		for _, b := range bs {
			for _, w := range b.ws {
				back := ""
				if w.prop != b.prop {
					if !writesBack(bs, w.prop, b.prop) {
						continue
					}
					back = "; the branch for " + w.prop + " writes " + b.prop + " back"
				}
				if linescan.WaivedAbove(f, w.line, marker, false) {
					continue
				}
				out = append(out, lint.Finding{Line: w.line + 1, Msg: d.Class + ".changed() branch for " + b.prop + " writes " + w.prop +
					" through " + w.call + " with no comparison against get" + upper(w.prop) + "() before it" + back + tail})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return dedupe(out), nil
}

// writesBack: a branch for x has an unguarded write of y.
func writesBack(bs []branch, x, y string) bool {
	for _, b := range bs {
		for _, w := range b.ws {
			if b.prop == x && w.prop == y {
				return true
			}
		}
	}
	return false
}

func dedupe(in []lint.Finding) []lint.Finding {
	var out []lint.Finding
	for _, x := range in {
		if len(out) == 0 || out[len(out)-1] != x {
			out = append(out, x)
		}
	}
	return out
}
