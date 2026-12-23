package blackbox

// n4_security_policy (#1193): the UserService lock-out and default auto-logoff slots and each
// authentication scheme's globalPasswordConfiguration, every value beside its type default,
// read-only, on a fake station.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// spRigPolicy is a station whose UserService changes the lock-out period (20 s, default 10 s) and
// holds a user, and whose DigestScheme changes the minimum length (12) and the history length (5)
// while the HTTPBasicScheme keeps every default and X509Scheme has no globalPasswordConfiguration.
func policyRig(t *testing.T) *Rig {
	t.Helper()
	r := stationRig(t)
	r.Station.Do(func(st *boxstation.Station) {
		services := st.Component(st.Root(), "Services", "baja:ServiceContainer", "")
		users := st.Component(services, "UserService", "baja:UserService", "")
		users.Children = append(users.Children,
			&boxstation.Node{Name: "lockOutPeriod", Type: "baja:RelTime", Value: "20000"},
			&boxstation.Node{Name: "lockOutEnabled", Type: "baja:Boolean", Value: true, AtDefault: true},
			&boxstation.Node{Name: "userPrototypes", Type: "baja:UserPrototypes", Value: "DECOY-PROTOTYPES"})
		st.Component(users, "admin", "baja:User", "").Children = []*boxstation.Node{
			{Name: "password", Type: "baja:Password", Value: "SECRET-PASSWORD-HASH"}}
		auth := st.Component(services, "AuthenticationService", "baja:AuthenticationService", "")
		schemes := st.Component(auth, "authenticationSchemes", "baja:Folder", "")
		digest := st.Component(schemes, "DigestScheme", "authn:DigestScheme", "")
		cfg := st.Component(digest, "globalPasswordConfiguration", "authn:GlobalPasswordConfiguration", "")
		cfg.Children = append(cfg.Children,
			&boxstation.Node{Name: "passwordHistoryLength", Type: "baja:Integer", Value: "5"},
			&boxstation.Node{Name: "passwordStrength", Type: "baja:PasswordStrength", Children: []*boxstation.Node{
				{Name: "minimumLength", Type: "baja:Integer", Value: "12"}}})
		basic := st.Component(schemes, "HTTPBasicScheme", "authn:HTTPBasicAuthenticationScheme", "")
		st.Component(basic, "globalPasswordConfiguration", "authn:GlobalPasswordConfiguration", "")
		st.Component(schemes, "X509Scheme", "authn:X509Scheme", "")
	})
	return r
}

// setting is the {value, default, is_default} entry of slot in a settings object.
func setting(t *testing.T, settings any, slot string) string {
	t.Helper()
	m, _ := settings.(map[string]any)
	return jsonOf(t, m[slot])
}

func TestSecurityPolicyReturnsEachValueBesideItsDefault(t *testing.T) {
	t.Parallel()
	out := policyRig(t).Srv.OK("n4_security_policy", nil)
	svc, _ := out["user_service"].(map[string]any)
	for slot, want := range map[string]string{
		"lockOutPeriod":             `{"default":10000,"is_default":false,"unit":"ms","value":20000}`,
		"lockOutEnabled":            `{"default":true,"is_default":true,"value":true}`,
		"maxBadLoginsBeforeLockOut": `{"default":5,"is_default":true,"value":5}`,
		"lockOutWindow":             `{"default":30000,"is_default":true,"unit":"ms","value":30000}`,
		"defaultAutoLogoffPeriod":   `{"default":900000,"is_default":true,"unit":"ms","value":900000}`,
	} {
		if got := setting(t, svc["settings"], slot); got != want {
			t.Errorf("user_service %s = %s, want %s", slot, got, want)
		}
	}
	schemes := objects(out["authentication_schemes"])
	if len(schemes) != 3 {
		t.Fatalf("schemes = %s", jsonOf(t, out["authentication_schemes"]))
	}
	digest, _ := schemes[0]["password_configuration"].(map[string]any)
	for slot, want := range map[string]string{
		"passwordStrength.minimumLength": `{"default":10,"is_default":false,"value":12}`,
		"passwordStrength.maximumLength": `{"default":64,"is_default":true,"value":64}`,
		"passwordHistoryLength":          `{"default":2,"is_default":false,"value":5}`,
		"expirationInterval":             `{"default":31536000000,"is_default":true,"unit":"ms","value":31536000000}`,
		"warningPeriod":                  `{"default":2592000000,"is_default":true,"unit":"ms","value":2592000000}`,
		"minPasswordChangeInterval":      `{"default":86400000,"is_default":true,"unit":"ms","value":86400000}`,
	} {
		if got := setting(t, digest["settings"], slot); got != want {
			t.Errorf("DigestScheme %s = %s, want %s", slot, got, want)
		}
	}
	if schemes[0]["scheme"] != "DigestScheme" || schemes[1]["scheme"] != "HTTPBasicScheme" {
		t.Errorf("schemes = %s", jsonOf(t, field(out["authentication_schemes"], "scheme")))
	}
}

func TestSecurityPolicyListsASchemeWithoutPasswordConfigurationWithANote(t *testing.T) {
	t.Parallel()
	out := policyRig(t).Srv.OK("n4_security_policy", nil)
	x509 := objects(out["authentication_schemes"])[2]
	note, _ := x509["note"].(string)
	if x509["scheme"] != "X509Scheme" || x509["password_configuration"] != nil || !strings.Contains(note, "globalPasswordConfiguration") {
		t.Errorf("X509Scheme = %s", jsonOf(t, x509))
	}
}

func TestSecurityPolicyIsReadOnlyAndReturnsNoOtherSlot(t *testing.T) {
	t.Parallel()
	r := policyRig(t)
	out := r.Srv.OK("n4_security_policy", nil)
	raw := jsonOf(t, out)
	for _, secret := range []string{"SECRET-PASSWORD-HASH", "DECOY-PROTOTYPES", "userPrototypes", "admin"} {
		if strings.Contains(raw, secret) {
			t.Errorf("the reply holds %q: %s", secret, raw)
		}
	}
	if _, ok := out["confirmation_token"]; ok || len(r.Lines("journal.jsonl")) != 0 {
		t.Errorf("a read left a token or a journal line: %s", raw)
	}
}

func TestSecurityPolicyNamesAnUnreadableServiceInsteadOfFailing(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	out := r.Srv.OK("n4_security_policy", nil)
	if out["user_service"] != nil || jsonOf(t, out["authentication_schemes"]) != "[]" ||
		!strings.Contains(jsonOf(t, out["notes"]), "UserService") || !strings.Contains(jsonOf(t, out["notes"]), "authenticationSchemes") {
		t.Errorf("out = %s", jsonOf(t, out))
	}
}
