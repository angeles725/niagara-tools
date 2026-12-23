package blackbox

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// The rollback of an untyped frozen slot written with another simple_type restores its declared type.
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

// A rollback says partial when the only secret was below the snapshot depth.
func TestSecretRemoveOnlyDeepSecretRollbackVerdict(t *testing.T) {
	r := verifiedRig(t)
	dev := r.Add("3", "Dev", "baja:Component")
	l1 := r.Add(dev.Handle, "l1", "baja:Component")
	l2 := r.Add(l1.Handle, "l2", "baja:Component")
	l3 := r.Add(l2.Handle, "l3", "baja:Component")
	addSlots(r, l3.Handle, &boxstation.Node{Name: "password", Type: "baja:Password", Value: "FAKE-deep"})
	done := r.Srv.RunWrite("n4_remove_component", removeArgs("Dev"))
	back := r.Srv.RunWrite("n4_rollback", Args{"batch_id": done["batch_id"]})
	if back["verdict"] != "partial" {
		t.Errorf("rollback %v; removal reported snapshot_truncated=%v", back["verdict"], jsonText(done["snapshot_truncated"]))
	}
}

// A slot with no type whose declared type cannot be read is refused, and nothing is written.
func TestSetSlotRefusesASlotOfNoReadableType(t *testing.T) {
	r := verifiedRig(t)
	ext := r.Add("3", "Ext", "kitBench:Unknown")
	addSlots(r, ext.Handle, &boxstation.Node{Name: "conversion", Value: "x"})
	text := r.Srv.Err("n4_set_slot", Args{"ord": Folder + "/Ext", "slot": "conversion", "value": "0.1;0.0",
		"value_type": "baja:Simple", "simple_type": "driver:LinearConversion"})
	if !strings.Contains(text, "its declared type cannot be read") {
		t.Errorf("refusal %s", text)
	}
	r.Station.Do(func(st *boxstation.Station) {
		if n := st.ByHandle(ext.Handle).Child("conversion"); n.Type != "" || n.Value != "x" {
			t.Errorf("station holds type %q value %v", n.Type, n.Value)
		}
	})
}

// A password in a status string cannot take a plain name; an empty text that holds no secret can.
func TestRenameOfASecretNamedText(t *testing.T) {
	r := verifiedRig(t)
	dev := r.Add("3", "Dev", "baja:Folder")
	addSlots(r, dev.Handle, &boxstation.Node{Name: "devicePassword", Type: "baja:StatusString",
		Display: "FAKE-statuspw {ok}", Children: []*boxstation.Node{
			{Name: "value", Value: "FAKE-statuspw"}, {Name: "status", Type: "baja:Status", Value: "0"}}},
		&boxstation.Node{Name: "password", Type: "baja:String", Value: ""})
	args := func(from string) Args {
		return Args{"items": []any{map[string]any{"parent_ord": Folder + "/Dev", "name": from, "new_name": "label"}}}
	}
	if text := r.Srv.Err("n4_rename_component", args("devicePassword")); !strings.Contains(text, "holds a secret") {
		t.Errorf("refusal %s", text)
	}
	if res := r.Srv.Call("n4_rename_component", args("password")); res.IsError {
		t.Errorf("empty text: %s", res.Text)
	}
}

// n4_apply leaves out a templateConfig value that a binding copies to a secret slot: known by the target's
// name (title) or type (code), and held in a plain text or in a status string (state).
func TestApplyLeavesOutAConfigBoundToASecret(t *testing.T) {
	r := verifiedRig(t)
	secretConfigs(r)
	var cfg, part string
	r.Station.Do(func(st *boxstation.Station) {
		golden := st.ByHandle("3").Child("Golden")
		cfg, part = golden.Child("templateConfig").Handle, golden.Child("Part").Handle
	})
	r.Set(cfg, "code", map[string]any{"nm": "p", "t": "baja:String", "v": "FAKE-code"})
	addSlots(r, cfg, &boxstation.Node{Name: "state", Type: "baja:StatusString", Display: "FAKE-state {ok}",
		Children: []*boxstation.Node{{Name: "value", Type: "baja:String", Value: "FAKE-state"}}})
	r.Set(part, "door", map[string]any{"nm": "p", "t": "baja:Password", "v": "x"})
	for source, target := range map[string]string{"code": "door", "state": "password"} {
		b := r.Add(cfg, "bind_"+source, "template:ConfigBinding")
		for k, v := range map[string]string{"sourceSlot": source, "targetOrd": "h:" + part, "targetSlot": target} {
			r.Set(b.Handle, k, map[string]any{"nm": "p", "t": "baja:String", "v": v})
		}
	}
	args := Args{"parent_ord": Folder, "golden": "Golden",
		"rows": []any{map[string]any{"name": "Copy1", "configs": map[string]any{}}}}
	dry := r.Srv.Dry("n4_apply", args)
	// the fake station takes no nested components in one add: the plan and the journaled intent are what is judged
	done := r.Srv.Call("n4_apply", Execute(args, dry["confirmation_token"]))
	plan, journal := jsonText(dry), jsonText(r.Lines("journal.jsonl"))
	if !strings.Contains(journal, "Copy1") {
		t.Fatalf("no intent journaled: %s", done.Text)
	}
	for _, slot := range []string{"label", "title", "code", "state"} {
		if !strings.Contains(plan, "templateConfig/"+slot) {
			t.Errorf("the plan does not name %s as left out", slot)
		}
	}
	for where, text := range map[string]string{"plan": plan, "reply": done.Text, "journal": journal} {
		if i := strings.Index(text, "FAKE-"); i >= 0 {
			t.Errorf("%s shows %s", where, text[i:min(len(text), i+12)])
		}
	}
}
