package blackbox

// n4_users_audit permissions_on (#1273): for each user the effective permissions on a given ORD, beside those on the
// user's own object, computed from the roles, their permissions maps and the applied category masks the station
// answers (a component with no mask takes its parent's). A reading of BUser.getPermissionsFor, not a login.
// Read-only, and no credential is read.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const pmTarget = "station:|slot:/Drivers/Plant/AHU/Fan"

// pmRig is uaRig plus: categories 2 (the user objects: the UserService carries mask {2}) and 3,5 (the equipment: the
// Plant folder carries mask 3,5, the AHU and the Fan none); the roles writer (2=rw), tech (3=rwi;5=rw;2=r) and
// viewer (3=r), and the users ops (writer), tech1 (tech) and mixed (viewer, writer).
func pmRig(t *testing.T) *Rig {
	t.Helper()
	r, _ := uaRig(t, uaLogins())
	r.Station.Do(func(st *boxstation.Station) {
		services := st.Root().Child("Services")
		str := func(name, v string) *boxstation.Node {
			return &boxstation.Node{Name: name, Type: "baja:String", Value: v}
		}
		perms := func(v string) *boxstation.Node {
			return &boxstation.Node{Name: "permissions", Type: "baja:PermissionsMap", Value: v}
		}
		for name, p := range map[string]string{"writer": "2=rw", "tech": "3=rwi;5=rw;2=r", "viewer": "3=r"} {
			role := st.Component(services.Child("RoleService"), name, "baja:Role", "")
			role.Children = append(role.Children, perms(p))
		}
		users := services.Child("UserService")
		users.CategoryMask = "2" // the "c" field of a load node, as a 4.15.6.20 station sends it
		for name, roles := range map[string]string{"ops": "writer", "tech1": "tech", "mixed": "viewer,writer"} {
			u := st.Component(users, name, "baja:User", "")
			u.Children = append(u.Children, str("roles", roles))
		}
		drivers := st.Component(st.Root(), "Drivers", "baja:Folder", "")
		plant := st.Component(drivers, "Plant", "baja:Folder", "")
		plant.CategoryMask = "3,5"
		st.Component(st.Component(plant, "AHU", "baja:Folder", ""), "Fan", "baja:Folder", "")
	})
	return r
}

func pmBits(t *testing.T, out map[string]any, name string) map[string]any {
	t.Helper()
	u := uaUser(t, out, name)
	return map[string]any{"target": u["permissions_on_target"], "own": u["permissions_on_user_object"], "differs": u["differs"]}
}

func TestUsersAuditPermissionsOnGivesTheBitsOnTheTargetBesideTheUsersOwnObject(t *testing.T) {
	t.Parallel()
	r := pmRig(t)
	out := r.Srv.OK("n4_users_audit", Args{"permissions_on": pmTarget})
	want := map[string]string{
		"admin": `{"differs":false,"own":"rwiRWI","target":"rwiRWI"}`, // a role that grants everything: all bits on both
		"ops":   `{"differs":true,"own":"rw","target":""}`,            // write on the user objects only, none on the equipment
		"tech1": `{"differs":true,"own":"r","target":"rwi"}`,          // the two categories of the mask add up
		"mixed": `{"differs":true,"own":"rw","target":"r"}`,           // two roles add up
		"ghost": `{"differs":false,"own":"","target":""}`,             // an unknown role grants nothing
	}
	for name, w := range want {
		if got := jsonOf(t, pmBits(t, out, name)); got != w {
			t.Errorf("%s = %s, want %s", name, got, w)
		}
	}
	p, _ := out["permissions_on"].(map[string]any)
	if p["ord"] != pmTarget || jsonOf(t, p["applied_category_mask"]) != "[3,5]" || p["mask_from"] != "/Drivers/Plant" {
		t.Errorf("a target with no mask takes its parent's: %s", jsonOf(t, p))
	}
	if jsonOf(t, p["user_objects"]) != `{"category_mask":[2],"mask_from":"/Services/UserService"}` {
		t.Errorf("user object mask: %s", jsonOf(t, p))
	}
	if basis, _ := p["basis"].(string); !strings.Contains(basis, "not a login") {
		t.Errorf("basis = %q", basis)
	}
	if !strings.Contains(jsonOf(t, p["not_applied"]), "credential") || !strings.Contains(jsonOf(t, p["not_applied"]), "app-provided") {
		t.Errorf("not_applied = %s", jsonOf(t, p["not_applied"]))
	}
}

func TestUsersAuditPermissionsOnReadsNoCredential(t *testing.T) {
	t.Parallel()
	r := pmRig(t)
	raw := jsonOf(t, r.Srv.OK("n4_users_audit", Args{"permissions_on": pmTarget}))
	for _, secret := range uaSecrets {
		if secret != "super" && strings.Contains(raw, secret) {
			t.Errorf("the reply holds %q", secret)
		}
	}
}

func TestUsersAuditWithoutPermissionsOnIsUnchanged(t *testing.T) {
	t.Parallel()
	r := pmRig(t)
	out := r.Srv.OK("n4_users_audit", nil)
	if _, has := out["permissions_on"]; has {
		t.Errorf("permissions_on in a reply that did not ask: %s", jsonOf(t, out["permissions_on"]))
	}
	if u := uaUser(t, out, "ops"); u["permissions_on_target"] != nil || u["differs"] != nil || len(u) != len(uaUser(t, out, "idle")) {
		t.Errorf("a user entry grew without the option: %s", jsonOf(t, u))
	}
	if masked := jsonOf(t, out["masked_slots"]); !strings.Contains(masked, `"permissions"`) {
		t.Errorf("masked_slots = %s", masked)
	}
}

func TestUsersAuditPermissionsOnIsNullNeverGuessedWhenNoMaskOrAnUnreadableOne(t *testing.T) {
	t.Parallel()
	r := pmRig(t)
	out := r.Srv.OK("n4_users_audit", Args{"permissions_on": "station:|slot:/Drivers"}) // no mask up to the root
	if u := pmBits(t, out, "ops"); jsonOf(t, u) != `{"differs":null,"own":"rw","target":null}` {
		t.Errorf("ops = %s", jsonOf(t, u))
	}
	if notes := jsonOf(t, out["notes"]); !strings.Contains(notes, "no category mask") {
		t.Errorf("notes = %s", notes)
	}
	r.Station.Do(func(st *boxstation.Station) {
		plant := st.Root().Child("Drivers").Child("Plant")
		plant.CategoryMask = "plant!"
	})
	out = r.Srv.OK("n4_users_audit", Args{"permissions_on": pmTarget})
	if u := pmBits(t, out, "tech1"); u["target"] != nil || u["differs"] != nil || u["own"] != "r" {
		t.Errorf("an unreadable mask: %s", jsonOf(t, u))
	}
	if notes := jsonOf(t, out["notes"]); !strings.Contains(notes, "/Drivers/Plant") || !strings.Contains(notes, "category mask") {
		t.Errorf("notes = %s", notes)
	}
}

func TestUsersAuditPermissionsOnRefusesAnOrdThatIsNotASlotPathBeforeReading(t *testing.T) {
	t.Parallel()
	r, sv := uaRig(t, uaLogins())
	if text := r.Srv.Err("n4_users_audit", Args{"permissions_on": "Drivers"}); !strings.Contains(text, "permissions_on") {
		t.Errorf("refusal %q", text)
	}
	if n := len(ordRequests(sv)); n != 0 {
		t.Errorf("a refused call read the station: %d", n)
	}
}

func TestUsersAuditPermissionsOnAMissingTargetIsNullWithANote(t *testing.T) {
	t.Parallel()
	r := pmRig(t)
	out := r.Srv.OK("n4_users_audit", Args{"permissions_on": "station:|slot:/Drivers/Nowhere"})
	if u := pmBits(t, out, "ops"); u["target"] != nil || u["own"] != "rw" {
		t.Errorf("ops = %s", jsonOf(t, u))
	}
	if notes := jsonOf(t, out["notes"]); !strings.Contains(notes, "/Drivers/Nowhere") {
		t.Errorf("notes = %s", notes)
	}
}

// On a 4.15.6.20 station a category mask is not a slot: the load node of a component carries it in its "c" field (the
// UserService "2", the station root "1", a component with none no field), the text a BQL categoryMask column prints.
// A user object with a mask of its own is judged by that mask, not by the UserService's (#1273).
func TestUsersAuditPermissionsOnTakesTheMaskOfAUserObjectFromItsOwnNode(t *testing.T) {
	t.Parallel()
	r := pmRig(t)
	r.Station.Do(func(st *boxstation.Station) {
		st.Root().Child("Services").Child("UserService").Child("tech1").CategoryMask = "3"
	})
	out := r.Srv.OK("n4_users_audit", Args{"permissions_on": pmTarget})
	if got := jsonOf(t, pmBits(t, out, "tech1")); got != `{"differs":false,"own":"rwi","target":"rwi"}` {
		t.Errorf("tech1 = %s", got)
	}
	if got := jsonOf(t, pmBits(t, out, "ops")); got != `{"differs":true,"own":"rw","target":""}` {
		t.Errorf("ops (no mask of its own) = %s", got)
	}
}
