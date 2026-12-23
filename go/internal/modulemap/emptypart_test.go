package modulemap

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// TestEmptyParts (#1744): the declarations are header lines: before the first table row, outside ``` fences.
func TestEmptyParts(t *testing.T) {
	got := EmptyParts(strings.Split("modularity: strict\n```\nempty-part: rt — fenced\n```\n"+
		"empty-part: ux — kept, see issue #12\r\nempty-part: wb —\nempty-part: web — x\nempty-part: se - x\n| a |\nempty-part: doc — late", "\n"))
	want := []EmptyPart{
		{Line: 5, Profile: "ux", Reason: "kept, see issue #12"},
		{Line: 6, Profile: "wb", Problem: "no reason (want empty-part: <profile> — <reason>)"},
		{Line: 7, Profile: "web", Reason: "x", Problem: "unknown profile \"web\" (want rt, ux, wb, se or doc)"},
		{Line: 8, Profile: "se", Problem: "no reason (want empty-part: <profile> — <reason>)"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("EmptyParts = %+v, want %+v", got, want)
	}
}

// TestAddConcernKeepsEmptyPart: the map writer keeps a declaration line.
func TestAddConcernKeepsEmptyPart(t *testing.T) {
	root := module(t)
	p := filepath.Join(root, lint.MapFile)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	const line = "empty-part: wb — kept for dependents"
	text := strings.Replace(string(b), "modularity: strict\n", "modularity: strict\n"+line+"\n", 1)
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil || text == string(b) {
		t.Fatal("no declaration written", err)
	}
	if code, out, errs := run(nil, "add-concern", "Battery", "--root", root); code != 0 {
		t.Fatalf("exit %d out %q err %q", code, out, errs)
	}
	if after, _ := os.ReadFile(p); !strings.Contains(string(after), "\n"+line+"\n") || !strings.Contains(string(after), "| battery |") {
		t.Errorf("map after add-concern:\n%s", after)
	}
}
