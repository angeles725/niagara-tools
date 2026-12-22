package blackbox

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// an untyped frozen slot, written with another simple_type, is rolled back with the NEW type.
func TestSecretUntypedFrozenSimpleTypeRollback(t *testing.T) {
	r := verifiedRig(t)
	r.Station.SetRegistry(map[string]any{
		"kitBench:Ext": map[string]any{"p": "baja:Component", "c": []any{
			dfxProp("conversion", map[string]any{"nm": "p", "t": "driver:DefaultConversion", "d": "Default", "v": ""})}},
		"baja:Component": map[string]any{}})
	ext := r.Add("3", "Ext", "kitBench:Ext")
	addSlots(r, ext.Handle, &boxstation.Node{Name: "conversion", Value: "x"}) // no type: frozen at its declared type
	args := Args{"ord": Folder + "/Ext", "slot": "conversion", "value": "0.1;0.0",
		"value_type": "baja:Simple", "simple_type": "driver:LinearConversion"}
	done := r.Srv.RunWrite("n4_set_slot", args)
	back := r.Srv.RunWrite("n4_rollback", Args{"batch_id": done["batch_id"]})
	r.Station.Do(func(st *boxstation.Station) {
		if n := st.ByHandle(ext.Handle).Child("conversion"); n.Type != "driver:DefaultConversion" {
			t.Errorf("rollback verdict %v; station type %q value %v", back["verdict"], n.Type, n.Value)
		}
	})
}

// the only secret is below the snapshot depth; its rollback answers verified.
func TestSecretRemoveOnlyDeepSecretRollbackVerdict(t *testing.T) {
	r := verifiedRig(t)
	dev := r.Add("3", "Dev", "baja:Component")
	l1 := r.Add(dev.Handle, "l1", "baja:Component")
	l2 := r.Add(l1.Handle, "l2", "baja:Component")
	l3 := r.Add(l2.Handle, "l3", "baja:Component")
	addSlots(r, l3.Handle, &boxstation.Node{Name: "password", Type: "baja:Password", Value: "FAKE-deep"})
	done := r.Srv.RunWrite("n4_remove_component", removeArgs("Dev"))
	back := r.Srv.RunWrite("n4_rollback", Args{"batch_id": done["batch_id"]})
	if back["verdict"] == "verified" {
		t.Errorf("rollback verified; removal reported snapshot_truncated=%v", jsonText(done["snapshot_truncated"]))
	}
}

// a StatusString password renamed to a plain name is not refused and is then shown.
func TestSecretRenameStatusStringPassword(t *testing.T) {
	r := verifiedRig(t)
	dev := r.Add("3", "Dev", "baja:Folder")
	addSlots(r, dev.Handle, &boxstation.Node{Name: "devicePassword", Type: "baja:StatusString",
		Display: "FAKE-statuspw {ok}", Children: []*boxstation.Node{
			{Name: "value", Value: "FAKE-statuspw"}, {Name: "status", Type: "baja:Status", Value: "0"}}})
	args := Args{"items": []any{map[string]any{"parent_ord": Folder + "/Dev", "name": "devicePassword", "new_name": "label"}}}
	if res := r.Srv.Call("n4_rename_component", args); res.IsError {
		return
	}
	done := r.Srv.RunWrite("n4_rename_component", args)
	if out := r.Srv.Call("n4_read_slots", Args{"ord": Folder + "/Dev"}).Text; strings.Contains(out, "FAKE-") {
		t.Errorf("rename verdict %v, then read: %s", done["verdict"], out)
	}
}

// n4_apply copies a golden templateConfig value that is bound to a "password" slot,
// although n4_set_slot refuses to write that config slot.
func TestSecretApplyCopiesBoundConfig(t *testing.T) {
	r := verifiedRig(t)
	secretConfigs(r)
	args := Args{"parent_ord": Folder, "golden": "Golden",
		"rows": []any{map[string]any{"name": "Copy1", "configs": map[string]any{}}}}
	dry := r.Srv.Dry("n4_apply", args)
	r.Srv.Call("n4_apply", Execute(args, dry["confirmation_token"]))
	if strings.Contains(jsonText(dry), "FAKE-") || strings.Contains(jsonText(r.Lines("journal.jsonl")), "FAKE-") {
		t.Errorf("FAKE-title is in the plan reply and/or journal.jsonl")
	}
}
