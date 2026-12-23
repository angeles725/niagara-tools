package persisthotwrite

import (
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/hotwrite"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// helper is the body of a private method that an entry calls, its name and the 0-based lines of the calls.
type helper struct {
	body  hotwrite.Body
	name  string
	calls []int
}

// helperBodies are the private methods that the method entry, whose body is at, calls (one level) and that are not
// among done, the bodies already read.
func helperBodies(lines []string, toks []javasrc.Token, entry string, at hotwrite.Body, done []hotwrite.Body) []helper {
	decls := javasrc.Decls(toks)
	from := slices.IndexFunc(decls, func(d javasrc.Decl) bool { return d.Name == entry && d.Line >= at.Start && d.Line <= at.End })
	if from < 0 {
		return nil
	}
	var out []helper
	for _, h := range linescan.Helpers(toks, decls, from) {
		d := decls[h.Decl]
		b := hotwrite.Body{Start: d.Line, End: toks[d.Body[1]].Line}
		if slices.ContainsFunc(done, func(o hotwrite.Body) bool { return o.End == b.End }) {
			continue
		}
		if i := slices.IndexFunc(out, func(o helper) bool { return o.body == b }); i >= 0 {
			out[i].calls = append(out[i].calls, toks[h.At].Line)
			continue
		}
		out = append(out, helper{b, d.Name, []int{toks[h.At].Line}})
	}
	return out
}

// checkedAt reports whether b is a helper whose every call in the entry body has a cadence guard, or an on-change
// check of p, before it.
func checkedAt(lines []string, entry hotwrite.Body, helpers []helper, b hotwrite.Body, p hotwrite.Prop, acc map[string]bool) bool {
	i := slices.IndexFunc(helpers, func(h helper) bool { return h.body == b })
	if i < 0 {
		return false
	}
	for _, line := range helpers[i].calls {
		at := strings.Index(lines[line], helpers[i].name)
		// A Prop that is not Simple is Hot unless an on-change check encloses the column.
		if at < 0 || !guarded(lines, entry.Start, line, at) && hotwrite.Hot(lines, entry, line, at, hotwrite.Prop{Name: p.Name}, acc) {
			return false
		}
	}
	return true
}
