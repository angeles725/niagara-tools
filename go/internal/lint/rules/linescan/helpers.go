package linescan

import (
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// Helper is one call of a private method of the caller's class: the token index of the called name and the index of
// the method in decls.
type Helper struct{ At, Decl int }

// Helpers lists, in source order, the calls in the body of decls[from] that run a private method of the same class: a
// bare or this. call whose name and argument count fit exactly one method of that class. One level: the calls that
// method makes are not followed. A method that a rule judges as an entry of its own is for the caller to leave out.
func Helpers(toks []javasrc.Token, decls []javasrc.Decl, from int) []Helper {
	d := decls[from]
	var out []Helper
	for k := d.Body[0]; k < d.Body[1]; k++ {
		if !bareCall(toks, k) {
			continue
		}
		args, match, matches := Args(toks, k+1), -1, 0
		for j, c := range decls {
			if c.Class != d.Class || c.Anonymous != d.Anonymous || c.Name != toks[k].Text {
				continue
			}
			n := len(c.Params)
			if n == args || n > 0 && strings.HasSuffix(c.Params[n-1], "...") && args >= n-1 {
				match, matches = j, matches+1
			}
		}
		if matches == 1 && match != from && decls[match].Private {
			out = append(out, Helper{k, match})
		}
	}
	return out
}

// Unchecked is Helpers without the calls that a check comes before: a token of the caller's body that check accepts, or
// an earlier call of a helper that holds one.
func Unchecked(toks []javasrc.Token, decls []javasrc.Decl, from int, check func(k int) bool) []Helper {
	calls := Helpers(toks, decls, from)
	holds := func(body [2]int) bool {
		for k := body[0]; k < body[1]; k++ {
			if check(k) {
				return true
			}
		}
		return false
	}
	for i, h := range calls {
		if holds([2]int{decls[from].Body[0], h.At}) ||
			slices.ContainsFunc(calls[:i], func(prev Helper) bool { return holds(decls[prev.Decl].Body) }) {
			return calls[:i]
		}
	}
	return calls
}
