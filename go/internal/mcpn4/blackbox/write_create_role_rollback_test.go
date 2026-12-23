package blackbox

// n4_rollback of an n4_create_role batch: the inverse removes the role, and is refused while that
// would change what other accounts hold.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// created is a rig after n4_create_role made lab_ops (1=r;4=rw) and its batch id.
func createdRole(t *testing.T, permissions string) (*roleRig, any) {
	t.Helper()
	r := newRoleRig(t)
	out := r.Srv.RunWrite("n4_create_role", roleArgs("lab_ops", permissions))
	if out["verdict"] != "verified" {
		t.Fatalf("create: %v", out)
	}
	return r, out["batch_id"]
}

func TestRollbackOfCreateRoleRemovesTheRoleAndVerifies(t *testing.T) {
	t.Parallel()
	r, id := createdRole(t, "1=r;4=rw")
	dry := r.Srv.Dry("n4_rollback", Args{"batch_id": id})
	if !same(planOf(dry)["ops"], []any{map[string]any{"nm": "v", "h": r.service, "n": "lab_ops"}}) {
		t.Errorf("rollback ops = %v", planOf(dry)["ops"])
	}
	if got := r.roles(); len(got) != 3 { // the dry run removed nothing
		t.Errorf("roles after the dry run = %v", got)
	}
	back := r.Srv.OK("n4_rollback", Execute(Args{"batch_id": id}, dry["confirmation_token"]))
	if back["verdict"] != "verified" {
		t.Errorf("rollback = %v", back)
	}
	if got := r.roles(); !reflect.DeepEqual(got, []string{"admin", "operator"}) {
		t.Errorf("roles = %v", got)
	}
	if view := batchView(t, r.Rig, back["batch_id"]); view["rollback_of"] != id || view["tool"] != "n4_rollback" || view["verdict"] != "verified" {
		t.Errorf("journal view = %v", view)
	}
	// outside the write budget, which the create spent once
	if !same(Dig(back, "write_budget", "executed"), 1) {
		t.Errorf("write_budget = %v", back["write_budget"])
	}
}

func TestRollbackOfCreateRoleIsRefusedWhileAUserHoldsTheRole(t *testing.T) {
	t.Parallel()
	r, id := createdRole(t, "1=r;4=rw")
	r.setUserRoles("ana", "operator,lab_ops")
	want := "role 'lab_ops' is still listed in the roles of user ana: removing it changes those users. Take the role off " +
		"each of them first (a user made by n4_create_user goes away by rolling that batch back first), then roll this batch back"
	if text := r.Srv.Err("n4_rollback", Args{"batch_id": id}); text != want {
		t.Errorf("refusal = %q", text)
	}
	if got := r.roles(); len(got) != 3 {
		t.Errorf("roles = %v", got)
	}
	r.setUserRoles("admin", "lab_ops")
	if text := r.Srv.Err("n4_rollback", Args{"batch_id": id}); !strings.Contains(text, "roles of user admin, ana:") {
		t.Errorf("refusal = %q", text)
	}
	// the role off every user: the rollback goes through
	r.setUserRoles("ana", "operator")
	r.setUserRoles("admin", "admin")
	if out := r.Srv.RunWrite("n4_rollback", Args{"batch_id": id}); out["verdict"] != "verified" {
		t.Errorf("rollback = %v", out)
	}
}

func TestRollbackOfCreateRoleReadsEscapedRoleNamesOfUsers(t *testing.T) {
	t.Parallel()
	r, id := createdRole(t, "1=r")
	r.setUserRoles("ana", "operator, lab$5fops") // $5f is the escape of '_'
	if text := r.Srv.Err("n4_rollback", Args{"batch_id": id}); !strings.Contains(text, "roles of user ana:") {
		t.Errorf("refusal = %q", text)
	}
}

func TestRollbackOfCreateRoleIsRefusedWhenALaterBatchWroteUnderTheRole(t *testing.T) {
	t.Parallel()
	r, id := createdRole(t, "1=r;4=rw")
	later := r.Srv.RunWrite("n4_set_slot", Args{"ord": roleOrdPrefix + "lab_ops", "slot": "enabled", "value_type": "baja:Boolean", "value": false})
	if later["verdict"] != "verified" {
		t.Fatalf("later batch: %v", later)
	}
	text := r.Srv.Err("n4_rollback", Args{"batch_id": id})
	if !strings.Contains(text, later["batch_id"].(string)+" (n4_set_slot)") {
		t.Errorf("refusal does not name the later batch: %q", text)
	}
	if got := r.roles(); len(got) != 3 {
		t.Errorf("roles = %v", got)
	}
}

func TestRollbackOfCreateRoleOfTheOnlySuperRoleIsRefused(t *testing.T) {
	t.Parallel()
	r, id := createdRole(t, "super")
	r.Station.Do(func(st *boxstation.Station) { // the AdminRole is gone: lab_ops is the only role that grants super
		roles := st.ByHandle(r.service)
		roles.Children = roles.Children[1:]
	})
	r.setUserRoles("admin", "operator")
	want := "role 'lab_ops' is the only role that grants super: the station refuses to remove it, and so does this " +
		"rollback; grant super through another role first"
	if text := r.Srv.Err("n4_rollback", Args{"batch_id": id}); text != want {
		t.Errorf("refusal = %q", text)
	}
	if got := r.roles(); !reflect.DeepEqual(got, []string{"operator", "lab_ops"}) {
		t.Errorf("roles = %v", got)
	}
}

func TestRollbackOfCreateRoleOfASuperRoleIsAllowedWhenAnotherGrantsSuper(t *testing.T) {
	t.Parallel()
	r, id := createdRole(t, "super") // admin (a baja:AdminRole) still grants super
	if out := r.Srv.RunWrite("n4_rollback", Args{"batch_id": id}); out["verdict"] != "verified" {
		t.Errorf("rollback = %v", out)
	}
	if got := r.roles(); !reflect.DeepEqual(got, []string{"admin", "operator"}) {
		t.Errorf("roles = %v", got)
	}
}

func TestRollbackOfCreateRoleRefusesWhenTheUserServiceCannotBeRead(t *testing.T) {
	t.Parallel()
	r, id := createdRole(t, "1=r")
	r.Station.Do(func(st *boxstation.Station) {
		services := st.Root().Child("Services")
		for i, c := range services.Children {
			if c.Name == "UserService" {
				services.Children = append(services.Children[:i], services.Children[i+1:]...)
				break
			}
		}
	})
	text := r.Srv.Err("n4_rollback", Args{"batch_id": id})
	if !strings.HasPrefix(text, "cannot roll back role 'lab_ops': station:|slot:/Services/UserService could not be read (") ||
		!strings.HasSuffix(text, "), so whether a user holds it is unknown") {
		t.Errorf("refusal = %q", text)
	}
	if got := r.roles(); len(got) != 3 {
		t.Errorf("roles = %v", got)
	}
}

// PRESERVE: the rollback of an n4_create_component batch ignores the users and roles of the station.
func TestRollbackOfCreateComponentIsUnchangedByTheRoleGuard(t *testing.T) {
	t.Parallel()
	r := newRoleRig(t, roleServiceOrd, Folder)
	out := r.Srv.RunWrite("n4_create_component", Args{"parent_ord": Folder, "name": "Pump", "type": "baja:Folder"})
	r.setUserRoles("ana", "operator,Pump")
	back := r.Srv.RunWrite("n4_rollback", Args{"batch_id": out["batch_id"]})
	if back["verdict"] != "verified" || len(r.Children()) != 0 {
		t.Errorf("rollback = %v, children %v", back, r.Children())
	}
}
