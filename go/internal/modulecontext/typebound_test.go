package modulecontext

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

func TestTypeFactsStayInsideTheirBoundAndCountWhatIsLeftOut(t *testing.T) {
	x := factIndex()
	java := "package a;\n"
	for i := range 80 {
		slots := map[string]typeindex.Slot{}
		for j := range maxTypeSlots + 3 {
			slots[fmt.Sprintf("slot%c", 'a'+j)] = typeindex.Slot{Kind: typeindex.Property, Type: "x.sys.BString",
				Default: strings.Repeat("d", 200)}
		}
		class := fmt.Sprintf("x.alpha.BT%02d", i)
		x.Types[fmt.Sprintf("alpha:T%02d", i)], x.Classes[class] = class, typeindex.Class{Slots: slots}
		java += "import " + class + ";\n"
	}
	root := moduleDir(t, map[string]string{"A-rt/src/a/BA.java": java + "import x.gone.BGone;\nclass BA {}\n"})
	got := facts(t, root, factVersion, saveIndex(t, x))
	size, types := 0, 0
	for _, l := range got {
		size += len(l) + 1
		if strings.HasPrefix(l, "alpha:T") {
			types++
		}
	}
	if size > maxTypeBytes {
		t.Errorf("%d bytes, bound %d", size, maxTypeBytes)
	}
	want := fmt.Sprintf("left out: %d types (type-index.sh slots --version %s <module:Type>)", 80-types, factVersion)
	if types == 0 || got[len(got)-1] != want {
		t.Errorf("%d types shown, last line %q, want %q", types, got[len(got)-1], want)
	}
	if !slices.Contains(got, "x.gone.BGone: not found in the index") ||
		!slices.Contains(got, "  +3 more slots") {
		t.Errorf("not-found row or slot count missing:\n%s", strings.Join(got, "\n"))
	}
}

func TestTypeFactsReadTheTargetRecordedForTheNameOfTheParts(t *testing.T) {
	state := "<!-- build-state.v1 -->\nmodule: Own\nniagara_target: " + factVersion + "\n<!-- /build-state.v1 -->\n"
	files := maps.Clone(usedModule)
	files["BUILD-STATE.md"] = state
	got := facts(t, moduleDir(t, files), "", saveIndex(t, factIndex()))
	if len(got) < 2 || !strings.HasPrefix(got[0], "Type facts for Niagara "+factVersion+" (niagara_target") {
		t.Errorf("got %q", got)
	}
}

func TestTypeFactsNeverDropANotFoundTypeSilently(t *testing.T) {
	java := "package a;\n"
	for i := range 200 {
		java += fmt.Sprintf("import x.gone.BGone%03d;\n", i)
	}
	root := moduleDir(t, map[string]string{"A-rt/src/a/BA.java": java + "class BA {}\n"})
	got := facts(t, root, factVersion, saveIndex(t, factIndex()))
	size, shown := 0, 0
	for _, l := range got {
		size += len(l) + 1
		if strings.HasSuffix(l, ": not found in the index") {
			shown++
		}
	}
	want := fmt.Sprintf("left out: %d types, %d of them not found in the index "+
		"(type-index.sh slots --version %s <module:Type>)", 200-shown, 200-shown, factVersion)
	if size > maxTypeBytes || shown == 0 || got[len(got)-1] != want {
		t.Errorf("%d bytes, %d not-found rows, last line %q, want %q", size, shown, got[len(got)-1], want)
	}
}

func TestTypeFactsAreDeterministicAndFollowTheIndex(t *testing.T) {
	root, x := moduleDir(t, usedModule), factIndex()
	dir := saveIndex(t, x)
	first := facts(t, root, factVersion, dir)
	if len(first) == 0 || !slices.Equal(first, facts(t, root, factVersion, dir)) {
		t.Fatalf("not deterministic: %q", first)
	}
	x.Classes["x.alpha.BPoll"] = typeindex.Class{Slots: map[string]typeindex.Slot{"rate": {Kind: typeindex.Property}}}
	if _, err := typeindex.Save(dir, x); err != nil {
		t.Fatal(err)
	}
	if got := facts(t, root, factVersion, dir); slices.Equal(got, first) || !slices.Contains(got, "  rate: property [flags unknown]") {
		t.Errorf("a rebuilt index did not change the section: %q", got)
	}
}

func TestTypeFactsLeaveTheRestOfThePacketAsItWas(t *testing.T) {
	req := Request{Text: "dashboard", Budget: DefaultBudget}
	src := DirSource("../../..")
	before := Select(req, src, nil)
	req.Module, req.IndexDir = moduleDir(t, usedModule), saveIndex(t, factIndex())
	facts(t, req.Module, factVersion, req.IndexDir) // records the target
	after := Select(req, src, nil)
	if len(after.Types) == 0 {
		t.Fatal("no type facts")
	}
	after.Types = nil
	if !reflect.DeepEqual(before, after) {
		t.Errorf("packet changed: %+v\n%+v", before, after)
	}
	if b, err := json.Marshal(before); err != nil || strings.Contains(string(b), `"types"`) {
		t.Errorf("a request with no module must keep its schema: %v %s", err, b)
	}
}
