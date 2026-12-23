package blackbox

import (
	"strings"
	"testing"
)

// An ordinary config bound to a slot of a known plain type is written, copied and replicated as before.
func TestAConfigBoundToAPlainSlotStillWorks(t *testing.T) {
	t.Parallel()
	row := map[string]any{"name": "Copy1", "configs": map[string]any{"code": "Room-2"}}
	for name, c := range map[string]struct {
		tool, carried string
		args          Args
	}{
		"set_slot by the config": {"n4_set_slot", "Room-2",
			Args{"ord": Folder + "/Golden/templateConfig", "slot": "code", "value": "Room-2", "value_type": "baja:String"}},
		"set_slot by a relative path": {"n4_set_slot", "Room-2",
			Args{"ord": Folder + "/Golden", "slot": "templateConfig/code", "value": "Room-2", "value_type": "baja:String"}},
		"apply": {"n4_apply", "Room-2", Args{"parent_ord": Folder, "golden": "Golden", "rows": []any{row}}},
		"copy":  {"n4_copy_component", "Room-1", rvCopy("Golden")},
		"replicate": {"n4_replicate_points", "Room-1", Args{"source_parent_ord": Folder, "points": []any{"Golden"},
			"targets": []any{map[string]any{"parent_ord": Folder + "/B"}}}},
	} {
		t.Run(name, func(t *testing.T) {
			r := verifiedRig(t)
			r.Add("3", "B", "baja:Folder")
			g := r.Add("3", "Golden", "baja:Component")
			part := r.Add(g.Handle, "Part", "baja:Component").Handle
			cfg := r.Add(g.Handle, "templateConfig", "template:TemplateConfig").Handle
			r.Set(cfg, "code", rvStr("Room-1"))
			r.Set(part, "title", rvStr("Room-1"))
			rvBind(r, cfg, "bind_code", "code", "h:"+part, "title")
			dry := r.Srv.Dry(c.tool, c.args)
			if got := jsonText(dry); !strings.Contains(got, c.carried) || strings.Contains(got, "templateConfig/code, ") ||
				c.tool == "n4_set_slot" && !strings.Contains(got, "Golden/Part slot title") {
				t.Errorf("plan = %s", got)
			}
			if c.tool == "n4_set_slot" {
				if out := r.Srv.OK(c.tool, Execute(c.args, dry["confirmation_token"])); out["verdict"] == nil {
					t.Errorf("out = %v", out)
				}
			}
		})
	}
}
