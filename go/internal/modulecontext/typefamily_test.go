package modulecontext

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

func pointWith(t *testing.T, slots map[string]typeindex.Slot, flags bool) []string {
	t.Helper()
	x := factIndex()
	x.Flags = flags
	x.Classes["x.alpha.BPoint"] = typeindex.Class{Super: "x.sys.BComponent", Slots: slots}
	root := moduleDir(t, map[string]string{"A-rt/src/a/BA.java": "package a;\nimport x.alpha.BPoint;\nclass BA {}\n"})
	return facts(t, root, factVersion, saveIndex(t, x))[1:]
}

// Slots that differ only in a trailing number share one line; any other difference starts another.
func TestTypeFactsPrintANumberedFamilyOnce(t *testing.T) {
	slots := map[string]typeindex.Slot{}
	num := func(f string) typeindex.Slot {
		return typeindex.Slot{Kind: typeindex.Property, Type: "x.sys.BNum", Default: "new BNum()", Flags: f}
	}
	for i := 1; i <= 16; i++ {
		f := "t"
		if i == 1 || i == 8 {
			f = "r"
		}
		if i == 10 || i == 16 {
			f = "ts"
		}
		slots[fmt.Sprintf("in%d", i)] = num(f)
	}
	slots["out1"], slots["out2"], slots["out3"] = num("-"), num("-"), num("-")
	slots["p01"], slots["p02"] = num("-"), num("-")
	slots["q1"], slots["q2"] = num("-"), typeindex.Slot{Kind: typeindex.Action, Flags: "-"}
	got := pointWith(t, slots, true)
	const def = ": property x.sys.BNum = new BNum()"
	want := []string{"alpha:Point (1 use)",
		"  in1, in8" + def + " [READONLY]",
		"  in2..in7, in9, in11..in15" + def + " [TRANSIENT]",
		"  in10, in16" + def + " [TRANSIENT|SUMMARY]",
		"  out1..out3" + def,
		"  p01" + def, "  p02" + def,
		"  q1" + def, "  q2: action"}
	if !slices.Equal(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The per-type bound counts lines; what is left out is counted in slots.
func TestTypeFactsBoundLinesPerTypeAndCountSlots(t *testing.T) {
	slots := map[string]typeindex.Slot{}
	for i := range maxTypeSlots {
		slots[fmt.Sprintf("a%c", 'a'+i)] = typeindex.Slot{Kind: typeindex.Action}
	}
	for i := 1; i <= 5; i++ {
		slots[fmt.Sprintf("z%d", i)] = typeindex.Slot{Kind: typeindex.Topic}
	}
	got := pointWith(t, slots, false)
	if len(got) != maxTypeSlots+2 || got[len(got)-1] != "  +5 more slots" {
		t.Errorf("got:\n%s", strings.Join(got, "\n"))
	}
}

// An index without flags marks no slot and says once how to get them.
func TestTypeFactsSayWhenTheIndexHasNoFlags(t *testing.T) {
	root := moduleDir(t, usedModule)
	x := factIndex()
	x.Flags = false
	for _, c := range x.Classes {
		for name, s := range c.Slots {
			s.Flags = ""
			c.Slots[name] = s
		}
	}
	got := facts(t, root, factVersion, saveIndex(t, x))
	want := "Each slot: kind, type and default; this index has no slot flags (unknown), rebuild it: " + buildIndex
	if !strings.HasSuffix(got[0], want) {
		t.Errorf("header: %q", got[0])
	}
	if strings.Contains(strings.Join(got[1:], "\n"), "[") {
		t.Errorf("a slot is marked:\n%s", strings.Join(got, "\n"))
	}
}
