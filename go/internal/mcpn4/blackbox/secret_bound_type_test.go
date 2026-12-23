package blackbox

// A templateConfig value that a ConfigBinding copies to a slot of a secret type is a secret, whatever the
// target slot is called and however its targetOrd names the component (#1805).

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const goldenPartOrd = "station:|slot:" + "/Folder/Golden/Part"

// boundCode is secretConfigs plus a text config "code" bound to the slot "door" of the part, which targetOrd
// names by its handle ("") or by the given ORD. declared leaves "door" out of the load: only the part's type
// says that it is a password.
func boundCode(t *testing.T, targetOrd string, declared bool) *Rig {
	t.Helper()
	r := verifiedRig(t)
	secretConfigs(r)
	var cfg, part string
	r.Station.Do(func(st *boxstation.Station) {
		golden := st.ByHandle("3").Child("Golden")
		cfg, part = golden.Child("templateConfig").Handle, golden.Child("Part").Handle
		if declared {
			st.ByHandle(part).Type = "kitBench:Door"
		}
	})
	r.Set(cfg, "code", map[string]any{"nm": "p", "t": "baja:String", "v": "FAKE-code"})
	if declared {
		r.Station.SetRegistry(map[string]any{
			"kitBench:Door": map[string]any{"p": "baja:Component", "c": []any{
				dfxProp("door", map[string]any{"nm": "p", "t": "baja:Password", "d": "Door", "v": ""})}},
			"baja:Component": map[string]any{}})
	} else {
		r.Set(part, "door", map[string]any{"nm": "p", "t": "baja:Password", "v": "x"})
	}
	if targetOrd == "" {
		targetOrd = "h:" + part
	}
	b := r.Add(cfg, "bind_code", "template:ConfigBinding")
	for k, v := range map[string]string{"sourceSlot": "code", "targetOrd": targetOrd, "targetSlot": "door"} {
		r.Set(b.Handle, k, map[string]any{"nm": "p", "t": "baja:String", "v": v})
	}
	return r
}

func TestAConfigBoundToAPasswordTypeIsNotWritten(t *testing.T) {
	t.Parallel()
	set := Args{"ord": Folder + "/Golden/templateConfig", "slot": "code", "value": "FAKE-newpw",
		"value_type": "baja:String"}
	apply := Args{"parent_ord": Folder, "golden": "Golden",
		"rows": []any{map[string]any{"name": "Copy1", "configs": map[string]any{"code": "FAKE-newpw"}}}}
	for name, c := range map[string]struct {
		targetOrd string
		declared  bool
		calls     map[string]Args
	}{
		"handle, loaded type":     {calls: map[string]Args{"n4_set_slot": set, "n4_apply": apply}},
		"handle, declared type":   {declared: true, calls: map[string]Args{"n4_set_slot": set, "n4_apply": apply}},
		"slot ORD, loaded type":   {targetOrd: goldenPartOrd, calls: map[string]Args{"n4_set_slot": set}},
		"slot ORD, declared type": {targetOrd: goldenPartOrd, declared: true, calls: map[string]Args{"n4_set_slot": set}},
	} {
		for tool, args := range c.calls {
			t.Run(name+" "+tool, func(t *testing.T) {
				r := boundCode(t, c.targetOrd, c.declared)
				res := r.Srv.Call(tool, args)
				if !res.IsError || !strings.Contains(res.Text, "secret") {
					t.Errorf("not refused as a secret: %s", res.Text)
				}
				if text := res.Text + jsonText(res.Structured); strings.Contains(text, "FAKE-") {
					t.Errorf("shows a secret: %s", text)
				}
			})
		}
	}
}

func TestACopyLeavesOutAConfigBoundToAPasswordType(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		targetOrd string
		declared  bool
	}{
		"handle, loaded type":     {},
		"handle, declared type":   {declared: true},
		"slot ORD, loaded type":   {targetOrd: goldenPartOrd},
		"slot ORD, declared type": {targetOrd: goldenPartOrd, declared: true},
	} {
		t.Run(name, func(t *testing.T) {
			r := boundCode(t, c.targetOrd, c.declared)
			args := Args{"parent_ord": Folder, "name": "Golden", "new_names": []any{"Golden2"}}
			dry := r.Srv.Dry("n4_copy_component", args)
			// the fake station takes no nested components in one add: the plan and the journaled intent are judged
			done := r.Srv.Call("n4_copy_component", Execute(args, dry["confirmation_token"]))
			plan, journal := jsonText(dry), jsonText(r.Lines("journal.jsonl"))
			if !strings.Contains(journal, "Golden2") {
				t.Fatalf("no intent journaled: %s", done.Text)
			}
			if !strings.Contains(plan, "templateConfig/code") {
				t.Errorf("the plan does not name templateConfig/code as left out")
			}
			for where, text := range map[string]string{"plan": plan, "reply": done.Text, "journal": journal} {
				if strings.Contains(text, "FAKE-") {
					t.Errorf("the %s shows a secret: %s", where, text)
				}
			}
		})
	}
}
