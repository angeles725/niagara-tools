package blackbox

// n4_create_user, the findings of the adversarial review (issue #1350): a station that renames the
// user (JD-A-001), a station that refuses the password over this connection (JD-A-002), a station
// that echoes the password (JD-A-007) and a station whose certificate is not verified (JD-A-008).

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// JD-A-001: the name was free when the plan was made and taken when op 1 arrived, so the station
// answers another name ("nn"). Ops 2 and 3 are addressed to the requested name: the batch stops
// before the password is sent, in-doubt, and says which user to remove.
func TestCreateUserStopsBeforeThePasswordWhenTheStationRenamesTheUser(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	var ops []string // guarded by the station lock
	r.Station.SetFaults(boxstation.Faults{Refuse: func(st *boxstation.Station, key string, arg map[string]any) error {
		list, _ := arg["ops"].([]any)
		op, _ := firstOp(list)
		if key != "syncTo" {
			return nil
		}
		if op["nm"] == "a" { // somebody else adds bob first
			st.Component(st.ByHandle(r.service), "bob", "baja:User", "")
		}
		ops = append(ops, op["nm"].(string)+" "+op["n"].(string))
		return nil
	}})
	text, id := executeErr(t, r.Rig, "n4_create_user", userArgs("bob", "operator"))
	for _, want := range []string{"is in-doubt", "User 'bob1' was added instead of 'bob' (the station renames a user whose name is taken)",
		"it is DISABLED and no password was sent", "remove it with n4_remove_component (station:|slot:/Services/UserService/bob1) and retry"} {
		if !strings.Contains(text, want) {
			t.Errorf("the reply lacks %q:\n%s", want, text)
		}
	}
	r.Station.Do(func(*boxstation.Station) {
		if len(ops) != 1 || !strings.HasPrefix(ops[0], "a ") {
			t.Errorf("ops that reached the station: %v", ops)
		}
	})
	if r.slot("bob1", "enabled") != false || r.slot("bob1", "authenticator", "password") != "<absent>" {
		t.Errorf("bob1: enabled %v, password %v", r.slot("bob1", "enabled"), r.slot("bob1", "authenticator", "password"))
	}
	view := batchView(t, r.Rig, id)
	if view["state"] != "in-doubt" || !same(view["inverse"], []any{map[string]any{"nm": "v", "h": r.service, "n": "bob1"}}) {
		t.Errorf("journal view = %v", view)
	}
}

// JD-A-002: the station refuses a password over a connection it does not trust.
func TestCreateUserNamesTheStationsRefusalOfAPasswordOverThisConnection(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	failAt(r, "/authenticator/password", "ValueError: Tried to decode a security-sensitive value in an insecure environment")
	text, _ := executeErr(t, r.Rig, "n4_create_user", userArgs("bob", "operator"))
	for _, want := range []string{"is in-doubt",
		"The station refused the password over this connection (typical behind a TLS-terminating proxy, or with " +
			"requireHttpsForPasswords set on Services/WebService)",
		"User 'bob' was created and is DISABLED without a password: remove it with n4_remove_component " +
			"(station:|slot:/Services/UserService/bob)"} {
		if !strings.Contains(text, want) {
			t.Errorf("the reply lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "finish it by hand") || strings.Contains(text, userPassword) {
		t.Errorf("the reply offers the wrong way out, or shows the password: %s", text)
	}
}

func TestCreateUserDryRunShowsRequireHttpsForPasswordsOrUnknown(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	if got := r.Srv.Dry("n4_create_user", userArgs("bob"))["require_https_for_passwords"]; got != "unknown" {
		t.Errorf("a station without Services/WebService: %v", got)
	}
	r.Station.Do(func(st *boxstation.Station) {
		web := st.Component(st.Root().Child("Services"), "WebService", "web:WebService", "")
		web.Children = append(web.Children, &boxstation.Node{Name: "requireHttpsForPasswords", Type: "baja:Boolean", Value: "true"})
	})
	if got := r.Srv.Dry("n4_create_user", userArgs("bob"))["require_https_for_passwords"]; got != "true" {
		t.Errorf("a station that holds it: %v", got)
	}
	if _, hashed := planOf(r.Srv.Dry("n4_create_user", userArgs("bob")))["require_https_for_passwords"]; hashed {
		t.Error("the value is part of the hashed plan")
	}
}

// JD-A-007: a station that answers an accepted op with the password in it: the journal, which keeps
// the replies of an in-doubt batch, never holds it.
func TestCreateUserJournalHoldsNoPasswordAStationEchoedOnSuccess(t *testing.T) {
	t.Parallel()
	r := newUserRig(t, func(u *userOptions) { u.env[userEnvName] = leakyPassword })
	r.Station.SetFaults(boxstation.Faults{
		Reply: func(_ *boxstation.Station, op map[string]any, reply any) any {
			if value, _ := Dig(op, "b", "v").(string); strings.HasSuffix(op["n"].(string), "/authenticator/password") {
				return []any{map[string]any{"id": "s", "echo": value, "nn": value}}
			}
			return reply
		},
		Refuse: func(_ *boxstation.Station, key string, arg map[string]any) error {
			list, _ := arg["ops"].([]any)
			if op, _ := firstOp(list); key == "syncTo" && strings.HasSuffix(op["n"].(string), "/enabled") {
				return errString("ValueError: the station says no")
			}
			return nil
		}})
	text, id := executeErr(t, r.Rig, "n4_create_user", userArgs("bob"))
	if !strings.Contains(text, "is in-doubt") || !strings.Contains(text, "***") {
		t.Fatalf("reply = %q", text)
	}
	journal := r.state(t)
	if !strings.Contains(journal, `"in_doubt": true`) || !strings.Contains(journal, "***") {
		t.Errorf("the journal holds no in-doubt record with the echo hidden: %q", journal)
	}
	for _, leak := range leaks(leakyPassword, map[string]string{"state directory": journal, "reply": text}) {
		t.Error(leak)
	}
	if view := batchView(t, r.Rig, id); view["state"] != "in-doubt" {
		t.Errorf("journal view = %v", view)
	}
}

// JD-A-008: a station whose certificate is not verified (--insecure-tls) gets no password unless the
// operator also passed --allow-insecure-tls-passwords.
func TestCreateUserRefusesAStationOnInsecureTLSWithoutTheOperatorsOptIn(t *testing.T) {
	t.Parallel()
	r := newUserRig(t, func(u *userOptions) { u.noTLSOptIn = true })
	want := "n4_create_user refuses a station that is on --insecure-tls (its certificate is not verified, so the " +
		"password could go to an impostor): start the server with --allow-insecure-tls-passwords to allow it"
	if text := r.refusal(t, userArgs("bob")); text != want {
		t.Errorf("dry run refusal = %q", text)
	}
	if text := r.Srv.Err("n4_create_user", Execute(userArgs("bob"), "x")); text != want {
		t.Errorf("execution refusal = %q", text)
	}
	r.untouched(t)
}

type errString string

func (e errString) Error() string { return string(e) }
