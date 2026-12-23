package blackbox

// Ordinary work beside a secret goes on, and what a write leaves out is said in the executed reply.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// devWith is a verified rig whose folder name holds the given slots.
func devWith(t *testing.T, name string, slots ...*boxstation.Node) *Rig {
	r := verifiedRig(t)
	dev := r.Add("3", name, "baja:Folder")
	r.Station.Do(func(st *boxstation.Station) {
		n := st.ByHandle(dev.Handle)
		n.Children = append(n.Children, slots...)
	})
	return r
}

func TestAThreeStarTextIsAnOrdinaryValue(t *testing.T) {
	t.Parallel()
	r := devWith(t, "Dev", &boxstation.Node{Name: "banner", Type: "baja:String", Value: "***"})
	r.Srv.RunWrite("n4_copy_component", Args{"parent_ord": Folder, "name": "Dev", "new_names": []any{"Dev2"}})
	set := Args{"ord": Folder + "/Dev", "slot": "banner", "value": "hello", "value_type": "baja:String"}
	r.Srv.RunWrite("n4_set_slot", set)
	set["value"] = "***"
	r.Srv.RunWrite("n4_set_slot", set)
	done := r.Srv.RunWrite("n4_remove_component", removeArgs("Dev"))
	back := r.Srv.RunWrite("n4_rollback", Args{"batch_id": done["batch_id"]})
	if back["verdict"] != "verified" {
		t.Errorf("rollback verdict = %v (%v)", back["verdict"], back)
	}
	if read := jsonText(r.Srv.OK("n4_read_slots", Args{"ord": Folder + "/Dev"})); !strings.Contains(read, `"***"`) {
		t.Errorf("banner did not come back: %s", read)
	}
}

func TestAComponentNameDoesNotMakeItsValueSlotSecret(t *testing.T) {
	t.Parallel()
	r := devWith(t, "Community", &boxstation.Node{Name: "value", Type: "baja:String", Value: "plain"})
	for tool, args := range map[string]Args{
		"n4_copy_component":   {"parent_ord": Folder, "name": "Community", "new_names": []any{"Community2"}},
		"n4_remove_component": removeArgs("Community"),
	} {
		dry := r.Srv.Dry(tool, args)
		if notes := jsonText(planOf(dry)["notes"]); strings.Contains(notes, "secret") {
			t.Errorf("%s leaves its value out: %s", tool, notes)
		}
	}
}

// A frozen status string loads with no type and no handle: only the load's marker says its value is masked.
func TestAMaskedStatusValueNeverReturnsToTheStation(t *testing.T) {
	t.Parallel()
	r := devWith(t, "Dev", &boxstation.Node{Name: "statusPassword", Children: []*boxstation.Node{
		{Name: "value", Value: "FAKE-status"}}})
	done := r.Srv.RunWrite("n4_remove_component", removeArgs("Dev"))
	back := r.Srv.RunWrite("n4_rollback", Args{"batch_id": done["batch_id"]})
	read := r.Srv.OK("n4_read_slots", Args{"ord": Folder + "/Dev"})
	if text := jsonText(read); strings.Contains(text, "***") {
		t.Errorf("the station holds the mask: %s", text)
	}
	noSecret(t, r, done, back, read)
}

func TestRemoveNamesInItsReplyWhatCannotComeBack(t *testing.T) {
	t.Parallel()
	r := secretRig(t)
	done := r.Srv.RunWrite("n4_remove_component", removeArgs("Dev"))
	namesSlots(t, done["secrets_not_restored"], "pwd", "password", "auth/password")
	if done["verdict"] != "verified" { // the removal itself is complete
		t.Errorf("remove verdict = %v", done["verdict"])
	}
}
