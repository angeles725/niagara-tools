// Package schemarisk is the B795 §795.4 slot-diff survival classifier behind toolbelt/schema-risk.sh: it
// reads the property, action and topic slots and the enum range of each type of two module snapshots, classifies each
// change and reports the worst cell (SAFE < LOSSY < OUTAGE), so a saved-data-breaking change is caught before
// deploy (a .bog binds by name, ungated). Limits L1-L9 are documented in toolbelt/schema-risk.sh.
package schemarisk

import (
	"cmp"
	_ "embed"
	"slices"
	"strings"
)

// table is the B795 §795.4 classifier table (change_kind,verdict,evidence,note), with the rows the kit added
// to it (change_superclass, and add_transient for #1819); SR-CSV pins it to
// tests/fixtures/schema-risk/b795-795.4.csv.
//
//go:embed b795-795.4.csv
var table string

// Row is one table row: the verdict of a change kind, its evidence and note.
type Row struct{ Verdict, Evidence, Note string }

// lookup is the table row of kind; a kind with no row is the UNKNOWN fail-safe (never downgrade on uncertainty).
func lookup(kind string) Row {
	for _, ln := range strings.Split(table, "\n")[1:] {
		if f := strings.Split(ln, ","); len(f) >= 4 && f[0] == kind {
			return Row{f[1], f[2], strings.Join(f[3:], ",")}
		}
	}
	return Row{"OUTAGE", "B795-795.2-failsafe", "default-fail-safe"}
}

// score is a verdict's severity, which is also the exit code: SAFE 0, LOSSY 1, anything else OUTAGE 2.
func score(verdict string) int {
	switch verdict {
	case "SAFE":
		return 0
	case "LOSSY":
		return 1
	}
	return 2
}

// Slot is one declared slot: Kind "property", "action" or "topic", its name, a property's type attribute ("" when
// only a field declares it), its flags expression and whether it overrides a slot that no class of the snapshot
// declares.
type Slot struct {
	Kind, Name, Type, Flags string
	Override                bool
}

// Change is one classified slot change: its change kind and the slot label ("<name>" or "<from>-><to>").
type Change struct{ Kind, Label string }

// side is one snapshot's slots: the last declaration of each name and its position, and every name in
// declaration order.
type side struct {
	by    map[string]Slot
	last  map[string]int
	order []string
}

func index(slots []Slot) side {
	s := side{by: map[string]Slot{}, last: map[string]int{}}
	for i, sl := range slots {
		s.by[sl.Name], s.last[sl.Name] = sl, i
		s.order = append(s.order, sl.Name)
	}
	return s
}

// names is the names of s that keep holds, in the order of their last declaration.
func (s side) names(keep func(Slot) bool) []string {
	var out []string
	for i, nm := range s.order {
		if s.last[nm] == i && keep(s.by[nm]) {
			out = append(out, nm)
		}
	}
	return out
}

func simple(typ string) bool { return typ != "" && !strings.Contains(typ, ":") }

// spellings are the types that are written without the module or the "B" of their class.
var spellings = map[string]string{"String": "BString", "boolean": "BBoolean", "int": "BInteger", "long": "BLong",
	"float": "BFloat", "double": "BDouble"}

// spelled is typ in one spelling, the class name: "String", "baja:String" and "BString" are one type.
func spelled(typ string) string {
	if name, ok := strings.CutPrefix(typ, "baja:"); ok {
		return "B" + name
	}
	return cmp.Or(spellings[typ], typ)
}

// Diff classifies every slot change from before to after: one rename when exactly one slot was removed and one
// added with the same kind and type (L1), else removals, additions, kind swaps (UNKNOWN, L3) and retypes; a
// reorder of an otherwise unchanged set lists every before slot as reorder_slot. Each category is listed in declaration
// order: the after snapshot's for additions, the before snapshot's for the others (bash printed gawk for-in
// hash order). A gone override of a slot from outside the snapshot is no change: the inherited slot stays.
// Last come the properties whose value may no longer be saved (flagChange): kept ones, and added overrides of
// such an outside slot, which may have saved it.
func Diff(before, after []Slot) []Change {
	a := index(after)
	b := index(slices.DeleteFunc(slices.Clone(before), func(s Slot) bool { _, kept := a.by[s.Name]; return s.Override && !kept }))
	removed := b.names(func(s Slot) bool { _, ok := a.by[s.Name]; return !ok })
	added := a.names(func(s Slot) bool { _, ok := b.by[s.Name]; return !ok })
	swapped := b.names(func(s Slot) bool { o, ok := a.by[s.Name]; return ok && o.Kind != s.Kind })
	retyped := b.names(func(s Slot) bool {
		o, ok := a.by[s.Name]
		return ok && o.Kind == s.Kind && spelled(o.Type) != spelled(s.Type) && o.Type != "" && s.Type != ""
	})
	var out, unsaved []Change
	for _, nm := range a.names(func(s Slot) bool { return s.Kind == "property" }) {
		o, kept := b.by[nm]
		if !kept && !a.by[nm].Override || kept && o.Kind != "property" {
			continue
		}
		if kind := flagChange(o.Flags, a.by[nm].Flags); kind != "" {
			unsaved = append(unsaved, Change{kind, nm})
		}
	}
	if len(removed) == 1 && len(added) == 1 && b.by[removed[0]].Kind == a.by[added[0]].Kind && b.by[removed[0]].Type == a.by[added[0]].Type {
		out = append(out, Change{"rename_slot", removed[0] + "->" + added[0]})
		removed, added = nil, nil
	} else if len(removed)+len(added)+len(swapped)+len(retyped) == 0 && reordered(b.order, a.order) {
		for _, nm := range b.order {
			out = append(out, Change{"reorder_slot", nm})
		}
		return append(out, unsaved...)
	}
	for _, nm := range removed {
		kind := "remove_slot_unknown"
		if s := b.by[nm]; s.Kind != "property" {
			kind = "remove_action_or_topic"
		} else if simple(s.Type) {
			kind = "remove_slot_simple"
		}
		out = append(out, Change{kind, nm})
	}
	for _, nm := range added {
		out = append(out, Change{"add_slot", nm})
	}
	for _, nm := range swapped {
		out = append(out, Change{"UNKNOWN", nm})
	}
	for _, nm := range retyped {
		kind := "retype_unknown"
		if simple(b.by[nm].Type) && simple(a.by[nm].Type) {
			kind = "retype_simple"
		}
		out = append(out, Change{kind, nm})
	}
	return append(out, unsaved...)
}

// reordered reports whether some before position holds another name in after (a missing one reads "").
func reordered(b, a []string) bool {
	for i, nm := range b {
		if i >= len(a) || a[i] != nm {
			return true
		}
	}
	return false
}
