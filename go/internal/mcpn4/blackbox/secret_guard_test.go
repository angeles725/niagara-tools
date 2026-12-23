package blackbox

// No write tool records, shows or sends a secret, or writes the mask that stands for one.

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// secretTagRig is tagRig with a String tag tst:password, a secret by its name, on Pt.
func secretTagRig(t *testing.T) (*dRig, Component) {
	d, pt := tagRig(t)
	for name, v := range map[string]string{"tst$3apassword": "FAKE-tag", "tst$3alabel": "old"} {
		if _, err := d.Station.AddSlot(pt.Handle, name, map[string]any{"nm": "p", "t": "baja:String", "v": v}, "m"); err != nil {
			t.Fatal(err)
		}
	}
	return d, pt
}

func noMaskOnPt(t *testing.T, d *dRig) {
	t.Helper()
	for _, c := range d.node("Pt").Children {
		if c.Value == any("***") {
			t.Fatalf("the station holds the mask in %s", c.Name)
		}
	}
}

func TestRemovingASecretTagAndRollingBackNeverWritesTheMask(t *testing.T) {
	t.Parallel()
	d, _ := secretTagRig(t)
	args := Args{"ords": []any{Folder + "/Pt"}, "remove": []any{"tst:password", "tst:label"}}
	dry := d.Srv.Dry("n4_set_tags", args)
	namesSlots(t, planOf(dry)["secrets_not_restored"], "tst$3apassword")
	namesSlots(t, planOf(dry)["notes"], "will not bring them back: tst$3apassword")
	done := d.Srv.OK("n4_set_tags", Execute(args, dry["confirmation_token"]))
	rb := d.rollback(done["batch_id"])
	noMaskOnPt(t, d)
	if rb["verdict"] != "partial" {
		t.Errorf("rollback verdict = %v (%v)", rb["verdict"], rb)
	}
	namesSlots(t, rb["secrets_not_restored"], "tst$3apassword")
	if d.node("Pt", "tst$3alabel") == nil || d.node("Pt", "tst$3apassword") != nil {
		t.Errorf("after the rollback label is missing or password is back")
	}
	noSecret(t, d.Rig, dry, done, rb)
}

func TestRollingBackOnlyASecretTagSaysThereIsNothingToRestore(t *testing.T) {
	t.Parallel()
	d, _ := secretTagRig(t)
	done := d.Srv.RunWrite("n4_set_tags", Args{"ords": []any{Folder + "/Pt"}, "remove": []any{"tst:password"}})
	text := d.Srv.Err("n4_rollback", Args{"batch_id": done["batch_id"]})
	namesSlots(t, text, "nothing to roll back", "tst$3apassword")
	noMaskOnPt(t, d)
	noSecret(t, d.Rig, done, text)
}

// valueWrites are, per write tool that takes a value, calls that put a made-up secret on a slot
// that holds one. Every other write tool is in noSecretValue, so a new tool has to be placed.
func valueWrites(t *testing.T, r *Rig) map[string][]Args {
	dev := Folder + "/Dev"
	set := func(ord, slot, valueType string) Args {
		return Args{"ord": ord, "slot": slot, "value": "FAKE-new", "value_type": valueType}
	}
	secretConfigs(r)
	tags := func(args Args) Args {
		args["ords"], args["allow_ad_hoc"] = []any{Folder + "/Pt"}, true
		return args
	}
	row := func(slot string) Args {
		return Args{"parent_ord": Folder, "golden": "Golden",
			"rows": []any{map[string]any{"name": "Copy1", "configs": map[string]any{slot: "FAKE-new"}}}}
	}
	return map[string][]Args{
		"n4_set_slot": {set(dev, "pwd", "baja:Simple"), set(dev, "password", "baja:String"),
			{"writes": []any{map[string]any(set(dev, "auth/password", "baja:String"))}},
			set(Folder+"/Golden/templateConfig", "label", "baja:Simple"),
			set(Folder+"/Golden/templateConfig", "title", "baja:String"), // bound to a target's password
			{"writes": []any{map[string]any(set(Folder+"/Golden/templateConfig", "title", "baja:String"))}}},
		"n4_set_tags": {tags(Args{"add": []any{map[string]any{"id": "x:password", "value": "FAKE-new"}}}), // Pt holds it
			tags(Args{"add": []any{map[string]any{"id": "x:apiKey", "value": "FAKE-new"}}})},
		"n4_apply": {row("label"), row("title")},
		"n4_deploy_template": {{"template_file": secretTemplate(t), "parent_ord": Folder, "name": "FC1",
			"settings": map[string]any{"Location": "FAKE-new"}}},
		"n4_invoke_action": {{"ord": dev, "action": "set", "arg": "FAKE-new", "arg_type": "baja:Password"},
			{"ord": dev, "action": "changePassword", "arg": "FAKE-new", "arg_type": "baja:String"}},
	}
}

// noSecretValue are the write tools whose arguments reach no slot that can hold a secret.
// n4_create_user takes no password argument: it keeps its own path (write_create_user_*_test.go).
var noSecretValue = strings.Fields(`n4_set_flags n4_create_component n4_create_role n4_create_user
	n4_add_history n4_add_alarm n4_ack_alarm n4_alarm_note n4_alarm_force_clear n4_alarm_ext_enable
	n4_remove_history n4_copy_component n4_replicate_points n4_create_link n4_rename_component
	n4_reorder_slots n4_discover_devices n4_discover_points n4_global_discover_run
	n4_make_station_template n4_register_bacnet_spyder n4_spyder_program n4_remove_component
	n4_rollback n4_save_station n4_set_schedule`)

// secretConfigs adds Golden, a template instance with a Password config "label" bound to its
// part's "note" and a text config "title" bound to the part's "password".
func secretConfigs(r *Rig) {
	root := r.Add("3", "Golden", "baja:Component")
	part := r.Add(root.Handle, "Part", "baja:Component")
	cfg := r.Add(root.Handle, "templateConfig", "template:TemplateConfig")
	r.Set(cfg.Handle, "label", map[string]any{"nm": "p", "t": "baja:Password", "v": "FAKE-label"})
	r.Set(cfg.Handle, "title", map[string]any{"nm": "p", "t": "baja:String", "v": "FAKE-title"})
	for source, target := range map[string]string{"label": "note", "title": "password"} {
		b := r.Add(cfg.Handle, "bind_"+source, "template:ConfigBinding")
		for k, v := range map[string]string{"sourceSlot": source, "targetOrd": "h:" + part.Handle, "targetSlot": target} {
			r.Set(b.Handle, k, map[string]any{"nm": "p", "t": "baja:String", "v": v})
		}
		r.Set(part.Handle, target, map[string]any{"nm": "p", "t": "baja:String", "v": "x"})
	}
}

// secretTemplate is the FanCoil .ntpl of writeops with its location setting a Password.
func secretTemplate(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "FanCoil.ntpl")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := zip.NewWriter(f)
	for _, name := range []string{"template-manifest.xml", "template.bog"} {
		data, err := os.ReadFile(filepath.Join("..", "writeops", "testdata", "template", "FanCoil", name))
		if err != nil {
			t.Fatal(err)
		}
		e, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Replace(string(data), `<p n="location" t="b:String"`, `<p n="location" t="b:Password"`, 1)
		if _, err := e.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNoWriteToolWritesASecretSlot(t *testing.T) {
	t.Parallel()
	d, pt := secretTagRig(t)
	r := d.Rig
	old := map[string]any{"nm": "p", "t": "baja:String", "v": "FAKE-old"}
	if _, err := d.Station.AddSlot(pt.Handle, "x$3apassword", old, "m"); err != nil {
		t.Fatal(err)
	}
	dev := r.Add("3", "Dev", "baja:Folder")
	r.Station.Do(func(st *boxstation.Station) {
		n := st.ByHandle(dev.Handle)
		n.Children = append(n.Children,
			&boxstation.Node{Name: "pwd", Type: "baja:Password", Value: "FAKE-dynamic"},
			&boxstation.Node{Name: "password", Type: "baja:String", Value: "FAKE-text"},
			&boxstation.Node{Name: "auth", Type: "baja:UsernameAndPassword", Children: []*boxstation.Node{
				{Name: "password", Type: "baja:String", Value: "FAKE-wrapped"}}})
	})
	calls := valueWrites(t, r)
	listed := map[string]bool{}
	for _, name := range noSecretValue {
		listed[name] = true
	}
	for name := range writeops.Impls {
		if (len(calls[name]) > 0) == listed[name] {
			t.Errorf("%s: give it a secret write in valueWrites, or list it in noSecretValue", name)
		}
	}
	for tool, list := range calls {
		for _, args := range list {
			res := r.Srv.Call(tool, args)
			switch {
			case !res.IsError:
				t.Errorf("%s %v was not refused: %s", tool, args, jsonText(res.Structured))
			case tool != "n4_invoke_action" && !strings.Contains(res.Text, " secret"): // it allows no such action
				t.Errorf("%s %v was refused for another reason: %s", tool, args, res.Text)
			}
			if text := res.Text + jsonText(res.Structured); strings.Contains(text, "FAKE-") {
				t.Errorf("%s shows a secret: %s", tool, text)
			}
		}
	}
	if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
		t.Errorf("a refused write was journaled: %s", jsonText(lines))
	}
	noSecret(t, r)
}

// The inverse of a batch that stops halfway is built from what was sent, not from the plan.
func TestAStoppedTagBatchJournalsNoMaskInItsInverse(t *testing.T) {
	t.Parallel()
	d, _ := secretTagRig(t)
	args := Args{"ords": []any{Folder + "/Pt"}, "remove": []any{"tst:password", "tst:label"}}
	dry := d.Srv.Dry("n4_set_tags", args)
	d.f.set(func(f *faults) {
		f.raw = func(frame map[string]any) (int, []byte) {
			if msgs := objects(frame["m"]); len(msgs) > 0 {
				arg, _ := Dig(msgs[0], "b", "scarg").(map[string]any)
				if ops := objects(arg["ops"]); len(ops) > 0 && ops[0]["n"] == "tst$3alabel" {
					return 500, nil
				}
			}
			return 0, nil
		}
	})
	text := d.Srv.Err("n4_set_tags", Execute(args, dry["confirmation_token"]))
	if journal := jsonText(d.Lines("journal.jsonl")); strings.Contains(journal, "***") || strings.Contains(text, "***") {
		t.Errorf("the mask is in the journal or the error: %s %s", text, journal)
	}
	noSecret(t, d.Rig, dry, text)
}
