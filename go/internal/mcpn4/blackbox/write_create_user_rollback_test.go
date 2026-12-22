package blackbox

// n4_rollback of an n4_create_user batch: the inverse removes the user, outside the write budget,
// and is refused when the user changed since, when a later batch used it, and when it is the last
// user that holds a role that grants super.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// createdUser is a rig after n4_create_user made bob with roles, and its batch id.
func createdUser(t *testing.T, roles ...string) (*userRig, any) {
	t.Helper()
	r := newUserRig(t)
	out := r.Srv.RunWrite("n4_create_user", userArgs("bob", roles...))
	if out["verdict"] != "verified" {
		t.Fatalf("create: %v", out)
	}
	return r, out["batch_id"]
}

func TestRollbackOfCreateUserRemovesTheUserOutsideTheBudget(t *testing.T) {
	t.Parallel()
	r, id := createdUser(t, "operator")
	dry := r.Srv.Dry("n4_rollback", Args{"batch_id": id})
	if !same(planOf(dry)["ops"], []any{map[string]any{"nm": "v", "h": r.service, "n": "bob"}}) {
		t.Errorf("rollback ops = %v", planOf(dry)["ops"])
	}
	if !strings.Contains(strings.Join(strs(planOf(dry)["notes"]), "|"), "removing a user does not remove its login records from the security history") {
		t.Errorf("notes = %v", planOf(dry)["notes"])
	}
	if got := r.users(); len(got) != 3 { // the dry run removed nothing
		t.Errorf("users after the dry run = %v", got)
	}
	back := r.Srv.OK("n4_rollback", Execute(Args{"batch_id": id}, dry["confirmation_token"]))
	if back["verdict"] != "verified" || len(r.users()) != 2 {
		t.Errorf("rollback = %v, users %v", back, r.users())
	}
	if !same(Dig(back, "write_budget", "executed"), 1) { // the create spent one; the rollback none
		t.Errorf("write_budget = %v", back["write_budget"])
	}
	if view := batchView(t, r.Rig, back["batch_id"]); view["rollback_of"] != id || view["verdict"] != "verified" {
		t.Errorf("journal view = %v", view)
	}
}

func TestRollbackOfCreateUserIsRefusedWhenTheUserChangedSince(t *testing.T) {
	t.Parallel()
	r, id := createdUser(t, "operator")
	r.setUserRoles("bob", "operator,viewer")
	want := "cannot roll back user 'bob': it no longer reads as batch " + id.(string) + " made it (roles): change it back, or remove it by hand"
	if text := r.Srv.Err("n4_rollback", Args{"batch_id": id}); text != want {
		t.Errorf("refusal = %q", text)
	}
	if len(r.users()) != 3 {
		t.Errorf("users = %v", r.users())
	}
	r.setUserRoles("bob", "operator")
	if out := r.Srv.RunWrite("n4_rollback", Args{"batch_id": id}); out["verdict"] != "verified" {
		t.Errorf("rollback = %v", out)
	}
}

func TestRollbackOfCreateUserIsRefusedWhenALaterBatchUsedTheUser(t *testing.T) {
	t.Parallel()
	r, id := createdUser(t, "operator")
	later := r.Srv.RunWrite("n4_set_slot", Args{"ord": userServiceOrd + "/bob", "slot": "fullName", "value_type": "baja:String", "value": "Bob"})
	if later["verdict"] != "verified" {
		t.Fatalf("later batch: %v", later)
	}
	text := r.Srv.Err("n4_rollback", Args{"batch_id": id})
	if !strings.Contains(text, later["batch_id"].(string)) || !strings.Contains(text, "n4_set_slot") {
		t.Errorf("refusal = %q", text)
	}
	if len(r.users()) != 3 {
		t.Errorf("users = %v", r.users())
	}
}

func TestRollbackOfCreateUserRefusesTheLastSuperuser(t *testing.T) {
	t.Parallel()
	r, id := createdUser(t, "admin")
	r.setUserRoles("admin", "operator") // bob is the only user that holds a role that grants super
	want := "user 'bob' is the only user that holds a role that grants super: the station refuses to remove it, and so does " +
		"this rollback; give another user such a role first"
	if text := r.Srv.Err("n4_rollback", Args{"batch_id": id}); text != want {
		t.Errorf("refusal = %q", text)
	}
	if len(r.users()) != 3 {
		t.Errorf("users = %v", r.users())
	}
	r.setUserRoles("admin", "admin") // another superuser exists again
	if out := r.Srv.RunWrite("n4_rollback", Args{"batch_id": id}); out["verdict"] != "verified" || len(r.users()) != 2 {
		t.Errorf("rollback = %v", out)
	}
}

// A user an operator already removed: refused at the dry run, and nothing is sent.
func TestRollbackOfCreateUserOfAGoneUserIsRefused(t *testing.T) {
	t.Parallel()
	r, id := createdUser(t, "operator")
	r.Station.Do(func(st *boxstation.Station) {
		users := st.ByHandle(r.service)
		for i, c := range users.Children {
			if c.Name == "bob" {
				users.Children = append(users.Children[:i], users.Children[i+1:]...)
				break
			}
		}
	})
	sent := 0
	r.Station.SetFaults(boxstation.Faults{Refuse: func(_ *boxstation.Station, sck string, _ map[string]any) error {
		if sck == "syncTo" {
			sent++
		}
		return nil
	}})
	text := r.Srv.Err("n4_rollback", Args{"batch_id": id})
	if !strings.Contains(text, "/bob is gone") || !strings.Contains(text, "nothing was changed") || sent != 0 {
		t.Errorf("sent %d, refusal = %q", sent, text)
	}
}
