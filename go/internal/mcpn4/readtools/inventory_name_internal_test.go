package readtools

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// TestSaveInventoryTakesTheNextNameWhenTheMillisecondIsTaken: two snapshots of one station in the
// same millisecond get the same base name; the second is saved as <base>-2.json instead of failing
// with "already exists", and the snapshot reports the name it was saved under.
func TestSaveInventoryTakesTheNextNameWhenTheMillisecondIsTaken(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	tools := &Tools{Ctx: &session.Context{StateDir: dir}}
	first := &invSnapshot{name: "inventory-lab-20261214T000000.000Z.json", station: "lab"}
	second := &invSnapshot{name: first.name, station: "lab"}
	p1, _, err := tools.saveInventory(first)
	if err != nil {
		t.Fatalf("first save: %v", err)
	}
	p2, _, err := tools.saveInventory(second)
	if err != nil {
		t.Fatalf("second save in the same millisecond: %v", err)
	}
	if want := "inventory-lab-20261214T000000.000Z-2.json"; filepath.Base(p2) != want || second.name != want {
		t.Fatalf("second save: path %s, name %s; want %s", p2, second.name, want)
	}
	if filepath.Base(p1) != first.name {
		t.Fatalf("first save renamed: %s", p1)
	}
}
