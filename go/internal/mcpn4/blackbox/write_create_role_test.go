package blackbox

// n4_create_role: a baja:Role under Services/RoleService with a permissions map and enabled, through
// the write pipeline (dry run, token, journal, read-back). The rollback is in
// write_create_role_rollback_test.go.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	roleServiceOrd = "station:|slot:/Services/RoleService"
	roleOrdPrefix  = roleServiceOrd + "/"
)

// roleRig is a verified write rig whose scope is exactly the RoleService (scopes, when given) and
// whose station holds Services/RoleService (admin: an AdminRole; operator: a baja:Role with
// permissions 1=r) and Services/UserService (admin holds admin, ana holds operator). The login user
// of the session is "admin", a superuser.
type roleRig struct {
	*Rig
	service string // the RoleService's handle
}

func newRoleRig(t *testing.T, scopes ...string) *roleRig {
	t.Helper()
	if len(scopes) == 0 {
		scopes = []string{roleServiceOrd}
	}
	r := &roleRig{Rig: writeRig(t, func(o *Options) { o.WriteScopes = scopes })}
	r.Station.Do(func(st *boxstation.Station) {
		services := st.Component(st.Root(), "Services", "baja:ServiceContainer", "")
		roles := st.Component(services, "RoleService", "baja:RoleService", "")
		r.service = roles.Handle
		st.Component(roles, "admin", "baja:AdminRole", "")
		op := st.Component(roles, "operator", "baja:Role", "")
		op.Children = append(op.Children, &boxstation.Node{Name: "permissions", Type: "baja:PermissionsMap", Value: "1=r"})
		users := st.Component(services, "UserService", "baja:UserService", "")
		for name, role := range map[string]string{"admin": "admin", "ana": "operator"} {
			u := st.Component(users, name, "baja:User", "")
			u.Children = append(u.Children, &boxstation.Node{Name: "roles", Type: "baja:String", Value: role})
		}
		// A station keeps enabled at true by default, so a role with enabled false carries the slot in a
		// load: the fake omits a false baja:Boolean as its own default, so a decoded boolean stands in.
		st.AfterAdd = func(_ *boxstation.Station, node *boxstation.Node) {
			if e := node.Child("enabled"); e != nil && e.Value == "false" {
				e.Value = false
			}
		}
	})
	r.ConnectVerified()
	return r
}

// roles are the names of the RoleService's children.
func (r *roleRig) roles() (out []string) {
	r.Station.Do(func(st *boxstation.Station) {
		for _, c := range st.ByHandle(r.service).Children {
			out = append(out, c.Name)
		}
	})
	return out
}

// slot is the value of a slot of role name on the station; ok is false when the role or slot is not there.
func (r *roleRig) slot(name, slot string) (v any, ok bool) {
	r.Station.Do(func(st *boxstation.Station) {
		if n := st.ByHandle(r.service).Child(name); n != nil {
			if s := n.Child(slot); s != nil {
				v, ok = s.Value, true
			}
		}
	})
	return v, ok
}

// setUserRoles changes the roles slot of user, as an operator would.
func (r *roleRig) setUserRoles(user, roles string) {
	r.Station.Do(func(st *boxstation.Station) {
		for _, c := range st.Root().Child("Services").Child("UserService").Children {
			if c.Name == user {
				c.Child("roles").Value = roles
			}
		}
	})
}

// roleArgs are n4_create_role arguments.
func roleArgs(name, permissions string) Args { return Args{"name": name, "permissions": permissions} }

// untouched fails the test unless the station holds exactly the roles it started with, nothing was
// journaled and no write was spent.
func (r *roleRig) untouched(t *testing.T) {
	t.Helper()
	if got := r.roles(); !reflect.DeepEqual(got, []string{"admin", "operator"}) {
		t.Errorf("roles = %v", got)
	}
	if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
		t.Errorf("journal = %v", lines)
	}
}

func TestCreateRoleDryRunPlansOneAddAndChangesNothing(t *testing.T) {
	t.Parallel()
	r := newRoleRig(t)
	var synced []map[string]any // guarded by the station lock
	r.Station.SetFaults(boxstation.Faults{OnSync: func(_ *boxstation.Station, op map[string]any) { synced = append(synced, op) }})
	dry := r.Srv.Dry("n4_create_role", roleArgs("lab_ops", "1=r;4=rw;5=r"))
	p := planOf(dry)
	wantOp := map[string]any{"nm": "a", "h": r.service, "n": "lab_ops", "b": map[string]any{"nm": "p", "t": "baja:Role", "s": []any{
		map[string]any{"nm": "p", "n": "enabled", "t": "baja:Boolean", "v": "true"},
		map[string]any{"nm": "p", "n": "permissions", "t": "baja:PermissionsMap", "v": "1=r;4=rw;5=r"}}}}
	if !same(p["ops"], []any{wantOp}) || !same(p["inverse"], []any{map[string]any{"nm": "v", "h": r.service, "n": "lab_ops"}}) {
		t.Errorf("plan = %v", p)
	}
	if dry["confirmation_token"] == "" || dry["confirmation_token"] == nil || dry["dry_run"] != true {
		t.Errorf("dry run = %v", dry)
	}
	if !same(dry["write_budget"], map[string]any{"executed": 0, "max": 200, "remaining": 200, "save_counts": false, "rollback_counts": false}) {
		t.Errorf("write_budget = %v", dry["write_budget"])
	}
	r.untouched(t)
	r.Station.Do(func(*boxstation.Station) {
		if len(synced) != 0 { // the dry run only read: no sync op reached the station
			t.Errorf("the station applied %v", synced)
		}
	})
}

func TestCreateRolePlanShowsTheNormalizedPermissions(t *testing.T) {
	t.Parallel()
	r := newRoleRig(t)
	dry := r.Srv.Dry("n4_create_role", Args{"name": "lab_ops", "permissions": " 5=r ; 04=wr;1=r ", "enabled": false})
	p := planOf(dry)
	slots := Dig(objects(p["ops"])[0], "b", "s")
	if !same(slots, []any{
		map[string]any{"nm": "p", "n": "enabled", "t": "baja:Boolean", "v": "false"},
		map[string]any{"nm": "p", "n": "permissions", "t": "baja:PermissionsMap", "v": "1=r;4=rw;5=r"}}) {
		t.Errorf("slots = %v", slots)
	}
	if !same(p["notes"], []any{"permissions are sent as '1=r;4=rw;5=r' (the entries ordered by category, the letters as r w i R W I)"}) {
		t.Errorf("notes = %v", p["notes"])
	}
}

func TestCreateRoleExecutesAndVerifiesWhatItRead(t *testing.T) {
	t.Parallel()
	r := newRoleRig(t)
	args := roleArgs("lab_ops", "1=r;4=rw;5=r")
	out := r.Srv.RunWrite("n4_create_role", args)
	if out["verdict"] != "verified" {
		t.Fatalf("reply = %v", out)
	}
	want := map[string]any{"name": "lab_ops", "type": "baja:Role", "enabled": true, "permissions": "1=r;4=rw;5=r"}
	if !same(out["requested"], want) || !same(out["observed"], want) {
		t.Errorf("requested %v, observed %v", out["requested"], out["observed"])
	}
	if got := r.roles(); !reflect.DeepEqual(got, []string{"admin", "operator", "lab_ops"}) {
		t.Errorf("roles = %v", got)
	}
	if v, _ := r.slot("lab_ops", "permissions"); v != "1=r;4=rw;5=r" {
		t.Errorf("permissions on the station = %v", v)
	}
	if !same(out["write_budget"], map[string]any{"executed": 1, "max": 200, "remaining": 199, "save_counts": false, "rollback_counts": false}) {
		t.Errorf("write_budget = %v", out["write_budget"])
	}
	view := batchView(t, r.Rig, out["batch_id"])
	if view["tool"] != "n4_create_role" || view["verdict"] != "verified" || view["state"] != "completed" ||
		!same(view["inverse"], []any{map[string]any{"nm": "v", "h": r.service, "n": "lab_ops"}}) ||
		!same(view["targets"], map[string]any{roleServiceOrd: r.service}) {
		t.Errorf("journal view = %v", view)
	}
	// the same token does not run twice
	text := r.Srv.Err("n4_create_role", Execute(args, "reused"))
	if text == "" || len(r.roles()) != 3 {
		t.Errorf("a second execution: %q, roles %v", text, r.roles())
	}
}

func TestCreateRoleDisabledAndEmptyAndSuper(t *testing.T) {
	t.Parallel()
	r := newRoleRig(t)
	if out := r.Srv.RunWrite("n4_create_role", Args{"name": "off", "permissions": "1=rwiRWI", "enabled": false}); out["verdict"] != "verified" ||
		!same(Dig(out, "observed", "enabled"), false) {
		t.Errorf("disabled role: %v", out)
	}
	if out := r.Srv.RunWrite("n4_create_role", roleArgs("nothing", "")); out["verdict"] != "verified" {
		t.Errorf("empty map: %v", out)
	}
	if out := r.Srv.RunWrite("n4_create_role", roleArgs("everything", "super")); out["verdict"] != "verified" ||
		Dig(out, "observed", "permissions") != "super" {
		t.Errorf("super role: %v", out)
	}
}

func TestCreateRoleReadBackThatDiffersIsAMismatch(t *testing.T) {
	t.Parallel()
	r := newRoleRig(t)
	r.Station.Do(func(st *boxstation.Station) {
		st.AfterAdd = func(_ *boxstation.Station, node *boxstation.Node) { node.Child("permissions").Value = "1=r" }
	})
	out := r.Srv.RunWrite("n4_create_role", roleArgs("lab_ops", "1=r;4=rw"))
	if out["verdict"] != "mismatch" || Dig(out, "observed", "permissions") != "1=r" || Dig(out, "requested", "permissions") != "1=r;4=rw" {
		t.Errorf("reply = %v", out)
	}
}

func TestCreateRoleRefusalsBeforeAToken(t *testing.T) {
	t.Parallel()
	long := "1=r;" + strings.Repeat("9", 12) + "=r"
	for _, c := range []struct {
		name, permissions, want string
	}{
		{"admin", "1=r", "role name 'admin' is refused: the station does not accept the role name admin in any case; choose another name"},
		{"ADMIN", "1=r", "role name 'ADMIN' is refused: the station does not accept the role name admin in any case; choose another name"},
		{"Admin", "1=r", "role name 'Admin' is refused: the station does not accept the role name admin in any case; choose another name"},
		{"bad name", "1=r", "name must be a plain slot name (letters, digits, underscore), got 'bad name'"},
		{"a/b", "1=r", "name must be a plain slot name (letters, digits, underscore), got 'a/b'"},
		{"operator", "1=r", "role 'operator' already exists under Services/RoleService: the station would add the new role under another name; choose another name, or change the existing role with n4_set_slot"},
		{"x", "1", "permissions entry '1' is not index=letters (for example 1=r;4=rw;5=r)"},
		{"x", "1=r=w", "permissions entry '1=r=w' is not index=letters (for example 1=r;4=rw;5=r)"},
		{"x", "0=r", "permissions entry '0=r': the category index must be a whole number from 1 to 2147483647"},
		{"x", "-1=r", "permissions entry '-1=r': the category index must be a whole number from 1 to 2147483647"},
		{"x", "a=r", "permissions entry 'a=r': the category index must be a whole number from 1 to 2147483647"},
		{"x", "1.5=r", "permissions entry '1.5=r': the category index must be a whole number from 1 to 2147483647"},
		{"x", long, "permissions entry '" + strings.Repeat("9", 12) + "=r': the category index must be a whole number from 1 to 2147483647"},
		{"x", "1=z", "permissions entry '1=z': the permissions must be one or more of the letters r w i R W I"},
		{"x", "1=", "permissions entry '1=': the permissions must be one or more of the letters r w i R W I"},
		{"x", "1=rx", "permissions entry '1=rx': the permissions must be one or more of the letters r w i R W I"},
		{"x", "1=r;1=w", "permissions: category 1 is listed twice"},
		{"x", "1=r;;2=w", "permissions has an empty entry (a stray ';'?): write index=letters entries joined by ';', for example 1=r;4=rw;5=r"},
		{"x", "1=r;", "permissions has an empty entry (a stray ';'?): write index=letters entries joined by ';', for example 1=r;4=rw;5=r"},
		{"x", "SUPER", "permissions entry 'SUPER' is not index=letters (for example 1=r;4=rw;5=r)"},
	} {
		r := newRoleRig(t)
		args := roleArgs(c.name, c.permissions)
		if text := r.Srv.Err("n4_create_role", args); text != c.want {
			t.Errorf("%s / %q: refusal\n got %q\nwant %q", c.name, c.permissions, text, c.want)
		}
		r.untouched(t)
		if lines := r.Lines("audit.jsonl"); len(lines) != 1 || lines[0]["outcome"] != "refused" || lines[0]["reason"] != c.want {
			t.Errorf("%s / %q: audit = %v", c.name, c.permissions, lines)
		}
	}
}

func TestCreateRoleSuperNeedsASuperuserSession(t *testing.T) {
	t.Parallel()
	r := newRoleRig(t)
	r.setUserRoles("admin", "operator") // the session user (admin) loses its super role
	want := "permissions \"super\" gives the role every permission: only a session user who is a superuser " +
		"(holds a role that grants super) may create one; the session user holds no role that grants super"
	if text := r.Srv.Err("n4_create_role", roleArgs("everything", "super")); text != want {
		t.Errorf("refusal = %q", text)
	}
	r.untouched(t)
	// a narrower map is accepted for the same session
	if out := r.Srv.RunWrite("n4_create_role", roleArgs("lab_ops", "1=r;4=rw")); out["verdict"] != "verified" {
		t.Errorf("narrow map: %v", out)
	}
}

func TestCreateRoleSuperIsRefusedWhenTheSessionUserCannotBeFound(t *testing.T) {
	t.Parallel()
	r := newRoleRig(t)
	r.Station.Do(func(st *boxstation.Station) {
		users := st.Root().Child("Services").Child("UserService")
		for i, c := range users.Children {
			if c.Name == "admin" { // the session user's account is gone
				users.Children = append(users.Children[:i], users.Children[i+1:]...)
				break
			}
		}
	})
	want := "permissions \"super\" gives the role every permission: only a session user who is a superuser " +
		"(holds a role that grants super) may create one; the session's user was not found under the user service"
	if text := r.Srv.Err("n4_create_role", roleArgs("everything", "super")); text != want {
		t.Errorf("refusal = %q", text)
	}
	r.untouched(t)
}

func TestCreateRoleNeedsTheRoleServiceInTheScopeExactly(t *testing.T) {
	t.Parallel()
	for _, scopes := range [][]string{
		{"station:|slot:/"}, {"station:|slot:/Services"}, {Folder}, {"station:|slot:/Services/RoleService/operator"},
	} {
		r := newRoleRig(t, scopes...)
		want := "n4_create_role needs a --write-scope entry that is exactly station:|slot:/Services/RoleService: a broader " +
			"entry such as station:|slot:/ does not qualify, because creating a role changes who may do what"
		if text := r.Srv.Err("n4_create_role", roleArgs("lab_ops", "1=r")); text != want {
			t.Errorf("scope %v: refusal = %q", scopes, text)
		}
		r.untouched(t)
	}
	// the RoleService named exactly, with or without a trailing slash, next to another entry
	for _, scopes := range [][]string{{roleServiceOrd}, {roleServiceOrd + "/"}, {Folder, roleServiceOrd}} {
		r := newRoleRig(t, scopes...)
		if out := r.Srv.RunWrite("n4_create_role", roleArgs("lab_ops", "1=r")); out["verdict"] != "verified" {
			t.Errorf("scope %v: %v", scopes, out)
		}
	}
}

func TestCreateRoleWithoutAnyWriteScopeIsRefused(t *testing.T) {
	t.Parallel()
	r := newRoleRig(t)
	r.Restart(func(o *Options) { o.WriteScopes = nil })
	r.ConnectVerified()
	if text := r.Srv.Err("n4_create_role", roleArgs("lab_ops", "1=r")); !strings.Contains(text, "every write is refused") {
		t.Errorf("refusal = %q", text)
	}
}

func TestCreateRoleRefusedByTheStationIsJournaledRefused(t *testing.T) {
	t.Parallel()
	r := newRoleRig(t)
	const station = "ValueError: Illegal child for parent"
	r.Station.SetFaults(refuseSSC("syncTo", station, nil))
	text, id := executeErr(t, r.Rig, "n4_create_role", roleArgs("lab_ops", "1=r"))
	assertRefused(t, r.Rig, text, id, station)
	if got := r.roles(); !reflect.DeepEqual(got, []string{"admin", "operator"}) {
		t.Errorf("roles = %v", got)
	}
}

// PRESERVE: a scope of exactly the RoleService opens no other tool, and n4_create_component still
// makes a component under a scope that covers its parent.
func TestCreateRoleLeavesTheOtherCreateToolsAlone(t *testing.T) {
	t.Parallel()
	r := newRoleRig(t)
	text := r.Srv.Err("n4_create_component", Args{"parent_ord": Folder, "name": "Pump", "type": "baja:Folder"})
	if !strings.Contains(text, "outside the write scope") {
		t.Errorf("n4_create_component refusal = %q", text)
	}
	r2 := newRoleRig(t, roleServiceOrd, Folder)
	out := r2.Srv.RunWrite("n4_create_component", Args{"parent_ord": Folder, "name": "Pump", "type": "baja:Folder"})
	if out["verdict"] != "verified" || Dig(out, "observed", "type") != "baja:Folder" {
		t.Errorf("n4_create_component = %v", out)
	}
}

func TestCreateRoleIsAServedWriteToolInTheWriteClass(t *testing.T) {
	t.Parallel()
	r := newRoleRig(t)
	tool := listedTools(r.Srv)["n4_create_role"]
	if tool == nil {
		t.Fatal("tools/list does not list n4_create_role")
	}
	ann, _ := tool["annotations"].(map[string]any)
	if ann["readOnlyHint"] != false || ann["destructiveHint"] != false {
		t.Errorf("annotations = %v", ann)
	}
	ro := NewRig(t, nil)
	if _, listed := listedTools(ro.Srv)["n4_create_role"]; listed {
		t.Error("a read-only server lists n4_create_role")
	}
}
