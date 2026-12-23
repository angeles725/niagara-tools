package blackbox

// n4_create_user when the station fails: a refused add is journaled refused and leaves no user; a
// failure after the add leaves the user disabled, says so, and stays in-doubt (n4_rollback refuses
// an in-doubt batch by design, so the reply names the way to remove the user).

import (
	"errors"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// failAt makes the station refuse the sync op whose slot path ends in suffix ("" is the add).
func failAt(r *userRig, suffix, text string) {
	r.Station.SetFaults(boxstation.Faults{Refuse: func(_ *boxstation.Station, key string, arg map[string]any) error {
		ops, _ := arg["ops"].([]any)
		op, _ := firstOp(ops)
		if key != "syncTo" {
			return nil
		}
		isAdd := op["nm"] == "a"
		if suffix == "" && isAdd || suffix != "" && strings.HasSuffix(op["n"].(string), suffix) {
			return errors.New(text)
		}
		return nil
	}})
}

func TestCreateUserAddRefusedByTheStationIsJournaledRefused(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	const station = "ValueError: cannot set role operator"
	failAt(r, "", station)
	text, id := executeErr(t, r.Rig, "n4_create_user", userArgs("bob", "operator"))
	assertRefused(t, r.Rig, text, id, station)
	if got := r.users(); len(got) != 2 {
		t.Errorf("users = %v", got)
	}
}

func TestCreateUserFailureAfterTheAddLeavesTheUserDisabledAndSaysSo(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		suffix, want string
		sent         int
	}{
		{"/authenticator/password", "User 'bob' was created and is DISABLED: its password was not set and it was not enabled.", 1},
		{"/enabled", "User 'bob' was created and its password was set, but it is still DISABLED (the enable did not complete).", 2},
	} {
		r := newUserRig(t)
		failAt(r, c.suffix, "ValueError: the station says no")
		text, id := executeErr(t, r.Rig, "n4_create_user", userArgs("bob", "operator"))
		for _, want := range []string{"is in-doubt", "op " + string(rune('0'+c.sent+1)) + " of 3 failed", c.want,
			"n4_rollback refuses an in-doubt batch, so remove the user with n4_remove_component " +
				"(station:|slot:/Services/UserService/bob) or finish it by hand with n4_set_slot"} {
			if !strings.Contains(text, want) {
				t.Errorf("after op %d the reply lacks %q:\n%s", c.sent, want, text)
			}
		}
		if !strings.Contains(text, `"nm":"v"`) || strings.Contains(text, userPassword) {
			t.Errorf("the reply lacks the inverse, or shows the password: %q", text)
		}
		if r.slot("bob", "enabled") != false || r.slot("bob", "roles") != "operator" {
			t.Errorf("after op %d: enabled %v, roles %v", c.sent, r.slot("bob", "enabled"), r.slot("bob", "roles"))
		}
		view := batchView(t, r.Rig, id)
		if view["state"] != "in-doubt" || view["verdict"] != "unverified" || view["tool"] != "n4_create_user" ||
			!same(view["inverse"], []any{map[string]any{"nm": "v", "h": r.service, "n": "bob"}}) {
			t.Errorf("journal view = %v", view)
		}
		if a := lastAudit(t, r.Rig); a["outcome"] != "error" || a["batch_id"] != id {
			t.Errorf("audit = %v", a)
		}
	}
}

func TestCreateUserFirstOpTransportFailureIsInDoubt(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	r.Station.SetHook(func(frame map[string]any) (int, []byte) {
		if msgs, _ := frame["m"].([]any); len(msgs) > 0 {
			if m, _ := msgs[0].(map[string]any); m["k"] == "callssc" {
				if b, _ := m["b"].(map[string]any); b["sck"] == "syncTo" {
					return 502, []byte("bad gateway")
				}
			}
		}
		return 0, nil
	})
	text, id := executeErr(t, r.Rig, "n4_create_user", userArgs("bob"))
	if !strings.Contains(text, "is in-doubt") || !strings.Contains(text, "may or may not have been created by op 1") {
		t.Errorf("reply = %q", text)
	}
	if view := batchView(t, r.Rig, id); view["state"] != "in-doubt" {
		t.Errorf("journal view = %v", view)
	}
}

// PRESERVE: n4_set_slot still refuses a baja:Password value with its own text, and the tool opens no
// other write tool's scope.
func TestCreateUserLeavesSetSlotAndCreateComponentAlone(t *testing.T) {
	t.Parallel()
	r := newUserRig(t, func(u *userOptions) { u.scopes = []string{userServiceOrd, Folder} })
	res := r.Srv.Request("tools/call", Args{"name": "n4_set_slot", "arguments": Args{"ord": Folder, "slot": "x",
		"value_type": "baja:Password", "value": "x"}})
	want := "argument value_type must be one of baja:Double, baja:Boolean, baja:String, baja:StatusNumeric, " +
		"baja:StatusBoolean, baja:Format, baja:RelTime, baja:Integer, baja:Simple; got 'baja:Password'"
	if Dig(res, "error", "message") != want {
		t.Errorf("n4_set_slot refusal = %v", res)
	}
	out := r.Srv.RunWrite("n4_create_component", Args{"parent_ord": Folder, "name": "Pump", "type": "baja:Folder"})
	if out["verdict"] != "verified" || Dig(out, "observed", "type") != "baja:Folder" {
		t.Errorf("n4_create_component = %v", out)
	}
}

func TestCreateUserIsAServedWriteToolInTheWriteClass(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	tool := listedTools(r.Srv)["n4_create_user"]
	if tool == nil {
		t.Fatal("tools/list does not list n4_create_user")
	}
	ann, _ := tool["annotations"].(map[string]any)
	if ann["readOnlyHint"] != false || ann["destructiveHint"] != false {
		t.Errorf("annotations = %v", ann)
	}
	props, _ := Dig(tool, "inputSchema", "properties").(map[string]any)
	for name := range props { // no argument holds a password
		if strings.Contains(strings.ToLower(name), "pass") && name != "password_env" && name != "password_file" {
			t.Errorf("argument %s", name)
		}
	}
	ro := NewRig(t, nil)
	if _, listed := listedTools(ro.Srv)["n4_create_user"]; listed {
		t.Error("a read-only server lists n4_create_user")
	}
}
