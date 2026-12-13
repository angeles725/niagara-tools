package writeops_test

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// A slot of the program's BacnetNIFolder is never renamed (live 2026-11-18: that made the compiler
// fail with its message lost): an item with any key but slot and name is refused at the dry run,
// whatever the server's schema lets through.
func TestSpyderProgramRefusesAnyItemKeyButSlotAndName(t *testing.T) {
	spyder := bacnetNet + "/$32012"
	cp := spyder + "/ControlProgram"
	folder := cp + "/BacnetNIFolder"
	c := &loads{nodes: obj(
		spyder, obj("", obj("h", "3e50d", "t", "honeywellBacnetSpyder:BacnetSpyder"), "ControlProgram", obj("t", "x")),
		cp, obj("", obj("h", "cp", "t", "honeywellSpyderTool:ControlProgram"), "BacnetNIFolder", obj("t", "x")),
		folder, obj("", obj("h", "f", "t", "honeywellBacnetSpyder:BacnetNIFolder"), "COMP1_A", obj("h", "o1", "t", "honeywellBacnetSpyder:NetworkAnalogInput"),
			"COMP1_A/objectName", obj("t", "baja:String", "v", "COMP1_A")),
	)}
	for _, key := range []string{"new_slot", "rename", "slot_name"} {
		args := obj("ord", spyder, "object_names", []any{obj("slot", "COMP1_A", "name", "COMP_A", key, "COMP_A")})
		if _, err := writeops.SpyderProgram.PlanWith(c, args, budget(10), nil); err == nil || !strings.Contains(err.Error(), "never renames a BacnetNIFolder slot") {
			t.Errorf("%s: err = %v", key, err)
		}
	}
	bad := obj("ord", spyder, "download", "all")
	if _, err := writeops.SpyderProgram.PlanWith(c, bad, budget(10), nil); err == nil || !strings.Contains(err.Error(), "full or quick") {
		t.Errorf("download all: err = %v", err)
	}
	ok := obj("ord", spyder, "object_names", []any{obj("slot", "COMP1_A", "name", "COMP_A")})
	if _, err := writeops.SpyderProgram.PlanWith(c, ok, budget(10), nil); err != nil {
		t.Errorf("slot and name only: %v", err)
	}
}
