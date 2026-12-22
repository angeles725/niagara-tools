package blackbox

// n4_remove_component leaves out a config bound to a secret, as a copy does (#1820).

import (
	"strings"
	"testing"
)

// boundRemovals are the three removals whose snapshot holds the config slot code of Golden.
var boundRemovals = map[string]Args{
	"the instance":       {"parent_ord": Folder, "name": "Golden"},
	"the templateConfig": {"parent_ord": Folder + "/Golden", "name": "templateConfig"},
	"the config slot":    {"parent_ord": Folder + "/Golden/templateConfig", "name": "code"},
}

// boundPaths is the config slot each removal reports as left out.
var boundPaths = map[string]string{"the instance": "templateConfig/code", "the templateConfig": "code",
	"the config slot": "code"}

// removeAndUndo removes, rolls the removal back and returns every reply, the journal and the audit.
func removeAndUndo(r *Rig, args Args) (text, leftOut string, back map[string]any) {
	dry := r.Srv.Dry("n4_remove_component", args)
	removed := r.Srv.OK("n4_remove_component", Execute(args, dry["confirmation_token"]))
	undo := Args{"batch_id": removed["batch_id"]}
	plan := r.Srv.Dry("n4_rollback", undo)
	back = r.Srv.OK("n4_rollback", Execute(undo, plan["confirmation_token"]))
	text = jsonText([]any{dry, removed, plan, back, r.Lines("journal.jsonl"), r.Lines("audit.jsonl")})
	return text, jsonText(removed["secrets_not_restored"]), back
}

func TestRemoveLeavesOutAConfigBoundToASecret(t *testing.T) {
	t.Parallel()
	for name, args := range boundRemovals {
		t.Run(name, func(t *testing.T) {
			r, _, part, cfg := rvGolden(t)
			rvBind(r, cfg, "bind_code", "code", "h:"+part, "door")
			text, leftOut, back := removeAndUndo(r, args)
			if strings.Contains(text, "FAKE-code") || !strings.Contains(leftOut, `"`+boundPaths[name]+`"`) {
				t.Errorf("replies, journal and audit = %s", text)
			}
			if back["verdict"] != "partial" {
				t.Errorf("rollback verdict = %v, want partial", back["verdict"])
			}
			written := jsonText(r.Srv.OK("n4_read_slots", Args{"ord": Folder + "/Golden"}))
			if strings.Contains(written, "***") {
				t.Errorf("the mask was written: %s", written)
			}
		})
	}
}

// A status value keeps its text in a child slot.
func TestRemoveLeavesOutABoundStatusConfig(t *testing.T) {
	t.Parallel()
	r, _, part, cfg := rvGolden(t)
	r.Set(cfg, "mode", map[string]any{"nm": "p", "t": "baja:StatusString",
		"s": []any{map[string]any{"nm": "p", "n": "value", "t": "baja:String", "v": "FAKE-mode"}}})
	rvBind(r, cfg, "bind_mode", "mode", "h:"+part, "door")
	text, _, _ := removeAndUndo(r, Args{"parent_ord": Folder + "/Golden/templateConfig", "name": "mode"})
	if strings.Contains(text, "FAKE-mode") {
		t.Errorf("replies, journal and audit = %s", text)
	}
}

func TestRemoveKeepsAConfigBoundToAPlainSlot(t *testing.T) {
	t.Parallel()
	for name, args := range boundRemovals {
		t.Run(name, func(t *testing.T) {
			r, _, part, cfg := rvGolden(t)
			r.Set(part, "title", rvStr("x"))
			rvBind(r, cfg, "bind_code", "code", "h:"+part, "title")
			text, leftOut, back := removeAndUndo(r, args)
			if !strings.Contains(text, "FAKE-code") || strings.Contains(leftOut, `"`+boundPaths[name]+`"`) {
				t.Errorf("replies, journal and audit = %s", text)
			}
			if back["verdict"] != "verified" && name != "the instance" {
				t.Errorf("rollback = %v", back)
			}
		})
	}
}
