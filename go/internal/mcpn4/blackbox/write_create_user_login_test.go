package blackbox

// n4_create_user with login_check: after a verified read-back, one HTTP Basic login of the new user
// over a client of its own, never retried, and never a cause of an authentication pause.

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func loginArgs() Args {
	return withArgs(userArgs("bob", "operator"), Args{"authentication_scheme": "HTTPBasicScheme", "login_check": true})
}

func TestCreateUserLoginCheckIsOkForAGoodPassword(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	dry := r.Srv.Dry("n4_create_user", loginArgs())
	if !containsNote(planOf(dry)["notes"], "login_check: after a verified read-back, one HTTP Basic login") {
		t.Errorf("notes = %v", planOf(dry)["notes"])
	}
	out := r.Srv.OK("n4_create_user", Execute(loginArgs(), dry["confirmation_token"]))
	if out["verdict"] != "verified" || Dig(out, "observed", "login_check") != "ok" {
		t.Fatalf("reply = %v", out)
	}
	// one login: the session request that opens it, and the one that closes it again
	if n := r.Station.Attempts("bob"); n != 2 {
		t.Errorf("the new user made %d requests", n)
	}
	if _, paused := r.Srv.OK("n4_describe_session", Args{})["auth_paused"]; paused {
		t.Error("the session is paused")
	}
}

func TestCreateUserLoginCheckFailsOnceForAWrongPasswordWithoutALatch(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	r.Station.Do(func(st *boxstation.Station) { // the station logs the user in under another password
		set := st.AfterSet
		st.AfterSet = func(st *boxstation.Station, leaf *boxstation.Node) {
			set(st, leaf)
			if leaf.Name == "password" {
				st.AddAccountLocked("bob", "Another-Value-77")
			}
		}
	})
	out := r.Srv.RunWrite("n4_create_user", loginArgs())
	if out["verdict"] != "verified" || Dig(out, "observed", "login_check") != "failed" {
		t.Fatalf("reply = %v", out)
	}
	if n := r.Station.Attempts("bob"); n != 1 { // exactly one request, no retry on the 401
		t.Errorf("the new user made %d requests", n)
	}
	if _, paused := r.Srv.OK("n4_describe_session", Args{})["auth_paused"]; paused {
		t.Error("a failed login check paused the session")
	}
	// the session itself still works
	if got := r.Srv.OK("n4_navigate", Args{}); got == nil {
		t.Error("the session is unusable")
	}
}

func TestCreateUserLoginCheckIsOffByDefaultAndNotRunOnAMismatch(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	if out := r.Srv.RunWrite("n4_create_user", withArgs(userArgs("bob"), nil)); Dig(out, "observed", "login_check") != nil {
		t.Errorf("a login check nobody asked for: %v", out)
	}
	if n := r.Station.Attempts("bob"); n != 0 {
		t.Errorf("the new user made %d requests", n)
	}
	r.Station.Do(func(st *boxstation.Station) {
		st.AfterAdd = func(st *boxstation.Station, node *boxstation.Node) {
			st.Component(node, "authenticator", "baja:PasswordAuthenticator", "")
			node.Child("roles").Value = "viewer" // the read-back differs
		}
	})
	args := loginArgs()
	args["name"] = "carl"
	out := r.Srv.RunWrite("n4_create_user", args)
	if out["verdict"] != "mismatch" || Dig(out, "observed", "login_check") != "not_run" {
		t.Errorf("reply = %v", out)
	}
	if n := r.Station.Attempts("carl"); n != 0 {
		t.Errorf("carl made %d requests", n)
	}
}

func containsNote(notes any, prefix string) bool {
	for _, n := range strs(notes) {
		if len(n) >= len(prefix) && n[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}
