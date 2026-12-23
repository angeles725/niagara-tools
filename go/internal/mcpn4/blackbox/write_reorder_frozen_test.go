package blackbox

// n4_reorder_slots against frozen slots at execute (#1184): the fake station applies the station's
// refusal (ComponentSlotMap.reorder: the count must equal the dynamic count, then a frozen slot is a
// FrozenSlotException) from the type contract it serves, so the execute path is tested, not only the
// dry run.

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// freeze makes baja:Folder declare name as a frozen property, as the registry does after a module
// change under a live session.
func (d *dRig) freeze(name string) {
	d.Station.SetRegistry(map[string]any{"baja:Folder": map[string]any{"c": []any{
		map[string]any{"st": "p", "n": name, "v": map[string]any{"nm": "p", "t": "baja:Folder"}}}}})
}

// The client keeps the type definitions of its session (#1166): the dry run read A as the frozen slot,
// then the station declares C frozen instead. The plan hash does not change, the token holds, and the
// station answers the FrozenSlotException at execute for the C the order lists.
func TestReorderSlotsExecuteNamingAFrozenSlotGetsTheStationsRefusal(t *testing.T) {
	t.Parallel()
	d := reorderRig(t)
	d.freeze("A")
	args := reorderArgs("C", "B")
	dry := d.Srv.Dry("n4_reorder_slots", args)
	d.freeze("C")
	text := d.Srv.Err("n4_reorder_slots", Execute(args, dry["confirmation_token"]))
	if !strings.Contains(text, "FrozenSlotException: C") {
		t.Errorf("reply = %q", text)
	}
	if got := d.children(); !slices.Equal(got, []string{"A", "B", "C"}) {
		t.Errorf("children after the refusal = %v", got)
	}
}

// The count rule comes first: an order that lists a frozen slot and every dynamic one is one too many.
func TestReorderSlotsStationCountsOnlyDynamicChildren(t *testing.T) {
	t.Parallel()
	d := reorderRig(t)
	args := reorderArgs("C", "B", "A")
	dry := d.Srv.Dry("n4_reorder_slots", args)
	d.freeze("A")
	text := d.Srv.Err("n4_reorder_slots", Execute(args, dry["confirmation_token"]))
	if !strings.Contains(text, "actual count 2 != param count 3") {
		t.Errorf("reply = %q", text)
	}
}

// With A frozen the station keeps it in front, and the dynamic children take the order given.
func TestReorderSlotsKeepsAFrozenSlotInFrontAtExecute(t *testing.T) {
	t.Parallel()
	d := reorderRig(t)
	d.freeze("A")
	done := d.Srv.RunWrite("n4_reorder_slots", reorderArgs("C", "B"))
	if done["verdict"] != "verified" {
		t.Errorf("done = %v", done)
	}
	if got := d.children(); !slices.Equal(got, []string{"A", "C", "B"}) {
		t.Errorf("children = %v", got)
	}
}

// The tool says what it can reorder: dynamic properties, not dynamic actions or topics (the BOX
// load lists properties, and a ReorderOp looks every name up as a property).
func TestReorderSlotsSaysOnlyPropertiesMove(t *testing.T) {
	t.Parallel()
	d := reorderRig(t)
	// The full text is n4_help's; the listing only says it moves properties.
	desc, _ := d.Srv.OK("n4_help", Args{"tool": "n4_reorder_slots"})["description"].(string)
	if !strings.Contains(desc, "dynamic properties") || !strings.Contains(desc, "dynamic actions and topics") {
		t.Errorf("description = %q", desc)
	}
	listed, _ := listedTools(d.Srv)["n4_reorder_slots"]["description"].(string)
	if !strings.Contains(listed, "dynamic properties") {
		t.Errorf("listed description = %q", listed)
	}
	notes, _ := planOf(d.Srv.Dry("n4_reorder_slots", reorderArgs("C", "A", "B")))["notes"].([]any)
	if !strings.Contains(fmt.Sprint(notes), "dynamic actions and topics") {
		t.Errorf("notes = %v", notes)
	}
}
