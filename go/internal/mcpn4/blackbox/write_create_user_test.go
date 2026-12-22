package blackbox

// n4_create_user: a baja:User under Services/UserService, added disabled with a flat body, given
// its password from an operator-approved source and enabled, through the write pipeline (dry run,
// token, journal, read-back). The refusals are in write_create_user_refusals_test.go, the secrecy
// of the password in write_create_user_secret_test.go and the rollback in
// write_create_user_rollback_test.go.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func TestCreateUserDryRunPlansThreeOpsAndChangesNothing(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	var synced []map[string]any // guarded by the station lock
	r.Station.SetFaults(boxstation.Faults{OnSync: func(_ *boxstation.Station, op map[string]any) { synced = append(synced, op) }})
	args := userArgs("bob", "operator")
	args["full_name"] = "Bob Lab"
	dry := r.Srv.Dry("n4_create_user", args)
	p := planOf(dry)
	wantOps := []any{
		map[string]any{"nm": "a", "h": r.service, "n": "bob", "b": map[string]any{"nm": "p", "t": "baja:User", "s": []any{
			map[string]any{"nm": "p", "n": "fullName", "t": "baja:String", "v": "Bob Lab"},
			map[string]any{"nm": "p", "n": "enabled", "t": "baja:Boolean", "v": "false"},
			map[string]any{"nm": "p", "n": "roles", "t": "baja:String", "v": "operator"},
			map[string]any{"nm": "p", "n": "authenticationSchemeName", "t": "baja:String", "v": "DigestScheme"}}}},
		map[string]any{"nm": "s", "h": r.service, "n": "bob/authenticator/password",
			"b": map[string]any{"nm": "p", "t": "baja:Password", "v": "<password from env " + userEnvName + ">"}},
		map[string]any{"nm": "s", "h": r.service, "n": "bob/enabled",
			"b": map[string]any{"nm": "p", "t": "baja:Boolean", "v": "true"}}}
	if !same(p["ops"], wantOps) || !same(p["inverse"], []any{map[string]any{"nm": "v", "h": r.service, "n": "bob"}}) {
		t.Errorf("plan = %v", p)
	}
	if dry["confirmation_token"] == "" || dry["confirmation_token"] == nil || dry["dry_run"] != true {
		t.Errorf("dry run = %v", dry)
	}
	if !same(dry["password"], map[string]any{"source": "env", "checked": true}) ||
		!same(dry["strength_rule"], map[string]any{"minimum_length": 10, "maximum_length": 64, "minimum_lower_case": 1,
			"minimum_upper_case": 1, "minimum_digits": 1, "minimum_special": 0}) {
		t.Errorf("password %v, strength_rule %v", dry["password"], dry["strength_rule"])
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

func TestCreateUserExecutesAddEnableAndVerifiesWhatItRead(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	args := userArgs("bob", "operator")
	args["full_name"] = "Bob Lab"
	out := r.Srv.RunWrite("n4_create_user", args)
	if out["verdict"] != "verified" {
		t.Fatalf("reply = %v", out)
	}
	want := map[string]any{"name": "bob", "type": "baja:User", "fullName": "Bob Lab", "enabled": true,
		"roles": []any{"operator"}, "authenticationSchemeName": "DigestScheme"}
	if !same(out["requested"], want) {
		t.Errorf("requested = %v", out["requested"])
	}
	observed, _ := out["observed"].(map[string]any)
	if observed["password"] != "not read back" || observed["admin_role"] != false || observed["authenticator"] != nil ||
		observed["name"] != "bob" || observed["enabled"] != true || observed["authenticationSchemeName"] != "DigestScheme" {
		t.Errorf("observed = %v", observed)
	}
	if _, shown := observed["login_check"]; shown {
		t.Errorf("a login check nobody asked for: %v", observed)
	}
	if got := r.slot("bob", "authenticator", "password"); got != userPassword {
		t.Errorf("the station holds a different password: %v", got != userPassword)
	}
	if r.slot("bob", "enabled") != "true" || r.slot("bob", "roles") != "operator" || r.slot("bob", "fullName") != "Bob Lab" {
		t.Errorf("slots: enabled %v roles %v", r.slot("bob", "enabled"), r.slot("bob", "roles"))
	}
	if !same(out["write_budget"], map[string]any{"executed": 1, "max": 200, "remaining": 199, "save_counts": false, "rollback_counts": false}) {
		t.Errorf("write_budget = %v", out["write_budget"])
	}
	view := batchView(t, r.Rig, out["batch_id"])
	if view["tool"] != "n4_create_user" || view["verdict"] != "verified" || view["state"] != "completed" ||
		!same(view["inverse"], []any{map[string]any{"nm": "v", "h": r.service, "n": "bob"}}) ||
		!same(view["targets"], map[string]any{userServiceOrd: r.service}) {
		t.Errorf("journal view = %v", view)
	}
	// the same token does not run twice
	if text := r.Srv.Err("n4_create_user", Execute(args, "reused")); text == "" || len(r.users()) != 3 {
		t.Errorf("a second execution: %q, users %v", text, r.users())
	}
}

func TestCreateUserFromASecretFileWithItsNewlineRemoved(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	out := r.Srv.RunWrite("n4_create_user", Args{"name": "bob", "roles": []any{}, "password_file": "bob.pw"})
	if out["verdict"] != "verified" || r.slot("bob", "authenticator", "password") != userPassword {
		t.Errorf("reply = %v", out)
	}
	if got := Dig(out, "observed", "roles"); !same(got, []any{}) {
		t.Errorf("roles = %v", got)
	}
}

func TestCreateUserAskedDisabledSendsNoEnableOp(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	args := withArgs(userArgs("bob", "operator", "viewer"), Args{"enabled": false})
	dry := r.Srv.Dry("n4_create_user", args)
	if ops := objects(planOf(dry)["ops"]); len(ops) != 2 {
		t.Fatalf("ops = %v", ops)
	}
	out := r.Srv.OK("n4_create_user", Execute(args, dry["confirmation_token"]))
	if out["verdict"] != "verified" || Dig(out, "observed", "enabled") != false ||
		!same(Dig(out, "observed", "roles"), []any{"operator", "viewer"}) {
		t.Errorf("reply = %v", out)
	}
	if r.slot("bob", "roles") != "operator,viewer" {
		t.Errorf("roles slot = %v", r.slot("bob", "roles"))
	}
}

func TestCreateUserChoosesTheSchemeAndASuperRoleIsANote(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	args := withArgs(userArgs("bob", "admin"), Args{"authentication_scheme": "HTTPBasicScheme"})
	dry := r.Srv.Dry("n4_create_user", args)
	if !strings.Contains(strings.Join(strs(planOf(dry)["notes"]), "|"), "a role of this user grants super") {
		t.Errorf("notes = %v", planOf(dry)["notes"])
	}
	out := r.Srv.OK("n4_create_user", Execute(args, dry["confirmation_token"]))
	if out["verdict"] != "verified" || Dig(out, "observed", "authenticationSchemeName") != "HTTPBasicScheme" ||
		Dig(out, "observed", "admin_role") != true {
		t.Errorf("reply = %v", out)
	}
}

func TestCreateUserReadBackThatDiffersIsAMismatch(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	r.Station.Do(func(st *boxstation.Station) {
		st.AfterAdd = func(st *boxstation.Station, node *boxstation.Node) {
			st.Component(node, "authenticator", "baja:PasswordAuthenticator", "")
			node.Child("roles").Value = "viewer" // the station changed the roles
		}
	})
	out := r.Srv.RunWrite("n4_create_user", userArgs("bob", "operator"))
	if out["verdict"] != "mismatch" || !same(Dig(out, "observed", "roles"), []any{"viewer"}) {
		t.Errorf("reply = %v", out)
	}
}

func TestACreateUserTokenRefusesAfterTheSourceChangedAndOnAnotherSession(t *testing.T) {
	t.Parallel()
	r := newUserRig(t, func(u *userOptions) {
		u.files["bob.pw"] = userPassword
	})
	args := Args{"name": "bob", "roles": []any{}, "password_file": "bob.pw"}
	dry := r.Srv.Dry("n4_create_user", args)
	if err := os.WriteFile(filepath.Join(r.secretDir, "bob.pw"), []byte("Another-Value-77"), 0o600); err != nil {
		t.Fatal(err)
	}
	text := r.Srv.Err("n4_create_user", Execute(args, dry["confirmation_token"]))
	if text != tokenMismatch {
		t.Errorf("refusal = %q, want %q", text, tokenMismatch)
	}
	if strings.Contains(text, userPassword) || strings.Contains(text, "Another-Value-77") {
		t.Errorf("the refusal shows a password: %q", text)
	}
	r.untouched(t)
	// the same source again: a fresh dry run, then a new n4_connect kills its token
	if err := os.WriteFile(filepath.Join(r.secretDir, "bob.pw"), []byte(userPassword), 0o600); err != nil {
		t.Fatal(err)
	}
	dry = r.Srv.Dry("n4_create_user", args)
	r.ConnectVerified()
	if text := r.Srv.Err("n4_create_user", Execute(args, dry["confirmation_token"])); !strings.HasPrefix(text, tokenMismatch+"; the token was issued in an earlier station session") {
		t.Errorf("a token of an earlier session: %q", text)
	}
	r.untouched(t)
}

// tokenMismatch is the refusal of a token that does not belong to the plan it is shown with.
const tokenMismatch = "confirmation_token does not match this tool, these arguments and this plan: run the dry run again"

// A token issued on one station does not execute on another: its plan names the station session.
func TestACreateUserTokenOfOneStationIsRefusedOnAnother(t *testing.T) {
	t.Parallel()
	r := newUserRig(t, func(u *userOptions) { u.otherStation = true })
	dry := r.Srv.Dry("n4_create_user", userArgs("bob"))
	r.Srv.OK("n4_connect", Args{"station": otherName, "expected_station": otherName})
	text := r.Srv.Err("n4_create_user", Execute(userArgs("bob"), dry["confirmation_token"]))
	if !strings.HasPrefix(text, tokenMismatch) {
		t.Errorf("refusal = %q", text)
	}
	r.untouched(t) // nothing was journaled or spent
	if got := r.users(); len(got) != 2 {
		t.Errorf("the first station's users = %v", got)
	}
}

func TestCreateUserSendsTheRealPasswordOnlyInTheWire(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	var bodies []string // guarded by the station lock
	r.Station.SetFaults(boxstation.Faults{Refuse: func(_ *boxstation.Station, key string, arg map[string]any) error {
		if key == "syncTo" {
			bodies = append(bodies, fmt.Sprint(arg))
		}
		return nil
	}})
	r.Srv.RunWrite("n4_create_user", userArgs("bob"))
	r.Station.Do(func(*boxstation.Station) {
		joined := strings.Join(bodies, "|")
		if len(bodies) != 3 || strings.Count(joined, userPassword) != 1 || strings.Contains(joined, "password from env") {
			t.Errorf("%d ops reached the station; the password shows %d times", len(bodies), strings.Count(joined, userPassword))
		}
	})
}
