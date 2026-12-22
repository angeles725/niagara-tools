package slotname

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/indexed"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// complex is the class every component and complex value descends from: only these have slots.
const complex = "javax.baja.sys.BComplex"

// target is what a slot name is looked up on: a class of the index and, for the file's own class, the slots it
// declares.
type target struct {
	label string            // how a row names the receiver (the declared simple name, or module:Type)
	class string            // the indexed class (the superclass, for the file's own class)
	own   map[string]string // slot -> kind of the file's own class; nil for a variable
	// dynamic are the names the file adds with add("name", ...): a lookup of one is the probe-then-add idiom of a
	// dynamic slot
	dynamic map[string]bool
}

func article(kind string) string {
	if kind == typeindex.Action {
		return "an action"
	}
	return "a " + kind
}

// judge is the finding for looking slot up with method on t, or false when it is fine or cannot be judged.
func (r rule) judge(t target, method, slot string, line int) (lint.Finding, bool) {
	expect := expects[method]
	call := method + `("` + slot + `")`
	if kind, ok := t.own[slot]; ok {
		if expect != "" && kind != expect {
			msg := `"` + slot + `" is ` + article(kind) + " of " + t.label + ", not " + article(expect)
			return finding(line, lint.Fail, call, t.label, msg), true
		}
		return lint.Finding{}, false
	}
	s, from, res := r.x.Slot(t.class, slot)
	switch {
	case res == typeindex.Unknown || !r.x.Extends(t.class, complex) || t.dynamic[slot]:
		return lint.Finding{}, false
	case res == typeindex.Found && (expect == "" || s.Kind == expect):
		return lint.Finding{}, false
	case res == typeindex.Found:
		msg := `"` + slot + `" is ` + article(s.Kind) + " of " + from + ", not " + article(expect)
		return finding(line, lint.Fail, call, t.label, msg), true
	case generic[t.class] || t.own == nil && bases[t.class]:
		return lint.Finding{}, false
	}
	where := t.class + " or its supertypes"
	if t.own != nil {
		where = t.label + "'s own annotations or on " + where
	}
	msg := `no slot "` + slot + `" on ` + where + " in the " + r.x.Version + " index (a dynamic slot is not in it)" +
		r.suggest(t, slot)
	return finding(line, lint.Warn, call, t.label, msg), true
}

func finding(line int, sev lint.Severity, call, label, msg string) lint.Finding {
	return lint.Finding{Line: line, Severity: sev, Msg: call + " on " + label + ": " + msg + guide}
}

// suggest names the slots of t nearest to slot: `; did you mean "a" or "b"?`.
func (r rule) suggest(t target, slot string) string {
	var names []string
	for _, n := range r.x.SlotsOf(t.class, "") {
		names = append(names, n.Name)
	}
	for n := range t.own {
		names = append(names, n)
	}
	near := indexed.Nearest(slot, names)
	for i := range near {
		near[i] = `"` + near[i] + `"`
	}
	switch len(near) {
	case 0:
		return ""
	case 1:
		return "; did you mean " + near[0] + "?"
	}
	return "; did you mean " + strings.Join(near[:len(near)-1], ", ") + " or " + near[len(near)-1] + "?"
}
