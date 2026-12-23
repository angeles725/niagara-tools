package blackbox

// A batch stopped halfway can list what undoes its sent ops only when its inverse is built from the
// replies (Impl.Inverse) or each planned entry says which op it undoes (Planned.Undoes). Every write
// tool is one or the other, or sends nothing to pair (#1787).

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// severalOps is a call that plans several ops, stopped at its second one.
type severalOps func(t *testing.T) (*Rig, Args)

// plannedInverse lists the write tools without Impl.Inverse. nil: one op per batch, or (global
// discover) an empty inverse.
var plannedInverse = map[string]severalOps{
	"n4_ack_alarm": nil, "n4_alarm_ext_enable": nil, "n4_alarm_force_clear": nil, "n4_alarm_note": nil,
	"n4_discover_devices": nil, "n4_discover_points": nil, "n4_global_discover_run": nil,
	"n4_invoke_action": nil, "n4_make_station_template": nil, "n4_remove_component": nil,
	"n4_remove_history": nil, "n4_reorder_slots": nil, "n4_save_station": nil, "n4_set_flags": nil,
	"n4_set_slot": func(t *testing.T) (*Rig, Args) {
		r, _, _ := batchRig(t)
		return r, Args{"writes": threeWrites()}
	},
	"n4_rename_component": func(t *testing.T) (*Rig, Args) {
		r := verifiedRig(t)
		r.Add("3", "P", "baja:Folder")
		r.Add("3", "Q", "baja:Folder")
		return r, Args{"items": []any{renameItem("P", "P2"), renameItem("Q", "Q2")}}
	},
	"n4_set_schedule": func(t *testing.T) (*Rig, Args) {
		return scheduleWriteRig(t), setSchedule("BoolSch", Args{"weekly": twoDays()})
	},
	"n4_spyder_program": func(t *testing.T) (*Rig, Args) { return newProgRig(t, true).Rig, progArgs },
}

func renameItem(name, to string) map[string]any {
	return map[string]any{"parent_ord": Folder, "name": name, "new_name": to}
}

func TestEveryWriteToolCanListTheInverseOfAHalfSentBatch(t *testing.T) {
	t.Parallel()
	planned := map[string]bool{}
	for _, tool := range registry.Default().Write {
		impl, ok := writeops.Impls[tool.Name]
		if !ok {
			t.Errorf("%s is not in writeops.Impls", tool.Name)
			continue
		}
		if impl.Inverse != nil {
			continue
		}
		planned[tool.Name] = true
		several, listed := plannedInverse[tool.Name]
		if !listed {
			t.Errorf("%s journals its planned inverse: add it to plannedInverse, with a call when it plans several ops",
				tool.Name)
		}
		if several == nil {
			continue
		}
		t.Run(tool.Name, func(t *testing.T) {
			r, args := several(t)
			if ops := objects(planOf(r.Srv.Dry(tool.Name, args))["ops"]); len(ops) < 2 {
				t.Fatalf("ops %v, want several", ops)
			}
			text := stopped(t, r, tool.Name, args, 2)
			if !strings.Contains(text, sentMarker+"[{") {
				t.Errorf("the inverse of the sent op is not listed: %s", text)
			}
		})
	}
	for name := range plannedInverse {
		if !planned[name] {
			t.Errorf("plannedInverse names %s, which is no write tool with a planned inverse", name)
		}
	}
}
