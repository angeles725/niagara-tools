// The no-Context rows of lint-null-context-write (issue #1263): a write that carries no Context at all, not a null one. With
// no user in the Context the platform runs neither the permission check nor the audit record (ComplexSlotMap.java:662-666,
// :814; ComponentSlotMap.java:1319-1325, :1366, :1683-1686; module-best-practices §7 rule T9). Three places make it common:
// a do<Action> with no Context parameter, a request handler, and the body of a thread, executor or worker task. Rows 1 and 2,
// in all three places: add( with two or three arguments, remove( with one, and a generated one-argument setter (setX(v)), on a
// component other than this. Row 3, in a thread body only: any set, setInt, ..., invoke with no Context argument as well.

package nullcontext

import (
	"regexp"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ctxOK waives a no-Context row: a `// null-context-ok: <reason>` comment line directly above the line of the call.
var ctxOK = regexp.MustCompile(`null-context-ok:[ \t]+\S`)

// place is a stretch of tokens that runs with no user, and how a row names it.
type place struct {
	rng    [2]int
	desc   string
	thread bool
}

// noContext lists the no-Context rows of a file, in line order; a line in done (it has a row already) gets none.
func noContext(f *javasrc.File, code []string, done map[int]bool) []lint.Finding {
	s := newSeeds(code)
	types := linescan.Declared(s.toks)
	var out []lint.Finding
	for _, p := range places(s) {
		for k := p.rng[0]; k+1 < p.rng[1]; k++ {
			line := s.toks[k].Line
			if done[line] || s.toks[k+1].Text != "(" {
				continue
			}
			if !component(s.toks, k, types) || !kind(s.toks, k, p.thread) || hasContext(s.toks, k+1) {
				continue
			}
			if before, vals := split(code[line], s.toks, k); !s.internal(line, before, vals) && !linescan.WaivedAbove(f, line, ctxOK, false) {
				done[line] = true
				out = append(out, lint.Finding{Line: line + 1, Msg: "no-Context write in " + p.desc + ": " + strings.TrimLeft(f.Raw[line], space)})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out
}

var generated = regexp.MustCompile(`^set[A-Z]`)

var setFamily = map[string]bool{"set": true, "setInt": true, "setBoolean": true, "setDouble": true, "setFloat": true,
	"setLong": true, "setString": true, "setEnum": true, "invoke": true}

// kind: the call at k is a structural change or a write the rule reads in this place.
func kind(toks []javasrc.Token, k int, thread bool) bool {
	n, name := linescan.Args(toks, k+1), toks[k].Text
	switch {
	case name == "add":
		return n == 2 || n == 3
	case name == "remove":
		return n == 1
	case thread && setFamily[name]:
		return n >= 1
	}
	return generated.MatchString(name) && !setFamily[name] && n == 1
}

// component: the call at k is made on a name that may be a component: not this, no receiver, a call result, a static class, or
// a name declared with a type that is not a component (a collection, a servlet response, an atomic).
func component(toks []javasrc.Token, k int, types map[string]string) bool {
	if k < 2 || toks[k-1].Text != "." || toks[k-2].Kind != javasrc.TokIdent {
		return false
	}
	r := toks[k-2].Text
	if r == "this" || r == "super" {
		return false
	}
	if t, ok := types[r]; ok {
		return len(t) > 1 && t[0] == 'B' && t[1] >= 'A' && t[1] <= 'Z' || t == "Component"
	}
	return r[0] < 'A' || r[0] > 'Z'
}

// hasContext: an argument of the call at open names a Context (cx, ctx, context, op or a name ending in Context).
func hasContext(toks []javasrc.Token, open int) bool {
	for _, t := range toks[open+1 : linescan.CloseParen(toks, open)] {
		l := strings.ToLower(t.Text)
		if t.Kind == javasrc.TokIdent && (l == "cx" || l == "ctx" || l == "context" || l == "op" || strings.HasSuffix(l, "context")) {
			return true
		}
	}
	return false
}

// split gives the code of the line before the call at k's receiver ends and the call's arguments as text.
func split(ln string, toks []javasrc.Token, k int) (string, []string) {
	before := ln
	if m := regexp.MustCompile(`[[:space:]]*\.[[:space:]]*` + regexp.QuoteMeta(toks[k].Text) + `[[:space:]]*\(`).FindStringIndex(ln); m != nil {
		before = ln[:m[0]]
	}
	var vals []string
	for _, a := range linescan.ArgRanges(toks, k+1) {
		var b strings.Builder
		for _, t := range toks[a[0]:a[1]] {
			b.WriteString(t.Text + " ")
		}
		vals = append(vals, b.String())
	}
	return before, vals
}
