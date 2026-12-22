package box

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// TestSecretSlotOnStationSlots holds real slots of Niagara 4.15: Tridium keeps some passwords in plain strings.
func TestSecretSlotOnStationSlots(t *testing.T) {
	for _, c := range []struct {
		name string
		typ  any
		want bool
	}{
		{"password", "baja:Password", true},
		{"clientSecret", nil, true},
		{"value", "baja:Password", true},
		{"devicePassword", "baja:String", true}, // andoverAC256:AndoverDevice
		{"sitePasswordHex", nil, true},          // mcquay:McQuayNetwork
		{"readWriteCommunity", "baja:String", true},
		{"airQualityApiKey", "baja:String", true},
		{"keyPassphrase", nil, true},
		{"requireHttpsForPasswords", nil, false},
		{"checkCommunityOnRequests", "baja:Boolean", false},
		{"checkCommunityOnRequests", nil, false},
		{"minPasswordChangeInterval", "baja:RelTime", false},
		{"displayName", "baja:String", false},
		{"tokenSnoop", "baja:String", false},
		{"authPass", "baja:String", true},
		{"userPwd", "baja:String", true},
		{"api$20key", "baja:String", true},
		{"SMTPPasswd", "baja:String", true},
		{"wpaPSK", "baja:String", true},
		{"private_key2", "baja:String", true},
		{"refreshToken", nil, true},
		{"tst$3apassword", "baja:String", true},
		{"communityName", "baja:String", false},
		{"secretariaNombre", "baja:String", false},
		{"credentialStatus", "baja:String", false},
		{"credentialDisable", nil, false},
		{"accessCredentialDisableFacets", nil, false},
		{"bypass", "baja:String", false},
		{"byPass", nil, false}, // a damper, a filter
		{"lowPass", nil, false},
		{"pass", "baja:String", true},
		{"userPass", nil, true},
		{"keyApi", "baja:String", false},
		{"removedManualPassword", nil, false},
		{"useExtendedMasterSecret", nil, false},
		{"name", "aapup:StoredCredential", true},
		{"name", "baja:UsernameAndPassword", true},
		{"devicepassword", "baja:String", true}, // the word anywhere in the name
		{"userPasswords", nil, true},
		{"SmtpPassWord", "baja:String", true},
		{"wifipassword", nil, true},
		{"contrase$f1aSmtp", "baja:String", true},
		{"apiTokens", "baja:String", true},
		{"claveSmtp", "baja:String", true},
		{"communityString", "baja:String", true},
		{"communityRoom", "baja:String", false},
		{"readCommunityString", "baja:String", true},
		{"SNMPcommunity", "baja:String", true}, // an acronym run into the word
		{"SMTPpwd", "baja:String", true},
		{"APIkey", "baja:String", true},
		{"WIFIsecret", "baja:String", true},
		{"wifiPSKkey", "baja:String", true},
		{"userPasscode", "baja:String", true},
		{"privKey", "baja:String", true},
		{"fieldBusPassword", "baja:String", true},
		{"setpointPassword", nil, true}, // ends in the secret: a setting word before it changes nothing
		{"passwordAge", nil, false},
		{"passwordTimeout", nil, false},
		{"passwordStrength", nil, false},
		{"passwordConfig", nil, false},
		{"passwordExpiration", nil, false},
		{"maxBadPasswords", nil, false},
		{"receivedTokens", nil, false}, // an MS/TP counter
		{"firstPass", nil, false},
		{"allPass", nil, false},
		{"mqttPass", "baja:String", true},
		{"highPass", nil, false},
		{"bandPass", nil, false},
		{"masterPassword", nil, true},
		{"passwordHistory", nil, true},      // the hashes of the earlier passwords
		{"password", "baja:Boolean", false}, // a known type that is no text decides alone
		{"transactionsPerToken", nil, false},
		{"passwordRequired", "baja:String", false},
		{"secureOnlyPasswordSet", nil, false}, // a flag: "set" as the last word
		{"readOnlyCommunity", "baja:String", true},
		{"userCredential", "baja:String", false}, // credential counts in a type only
		{"net/password", nil, true},
	} {
		if got := SecretSlot(c.name, c.typ); got != c.want {
			t.Errorf("SecretSlot(%q, %v) = %v, want %v", c.name, c.typ, got, c.want)
		}
	}
}

// loaded is the flat tree of one component, hidden as a load hides it.
func loaded(t *testing.T, tree string) *pyjson.Object {
	t.Helper()
	out := pyjson.NewObject()
	if err := flatten(mustObject(t, tree), "", out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestOnlyAStatusStringNamesItsValueSlot(t *testing.T) {
	out := loaded(t, `{"h":"1","t":"baja:Folder","s":[
		{"n":"statusPassword","t":"baja:StatusString","s":[{"n":"value","v":"FAKE-typed"}]},
		{"n":"statusPasswd","s":[{"n":"value","v":"FAKE-untyped"}]},
		{"n":"Community","h":"2","t":"baja:Folder","s":[{"n":"value","t":"baja:String","v":"plain"}]},
		{"n":"Pass","h":"3","s":[{"n":"value","v":"plain"}]}]}`)
	for path, want := range map[string]string{"statusPassword/value": Masked, "statusPasswd/value": Masked,
		"Community/value": "plain", "Pass/value": "plain"} {
		if got, _ := Node(out, path).Get("v"); got != want {
			t.Errorf("%s = %v, want %v", path, got, want)
		}
	}
}

// The mask is known by the marker of the load, not by its text.
func TestRecordedHoldsAMarkedValueNotThreeStars(t *testing.T) {
	ordinary := mustObject(t, `{"nm":"s","n":"banner","b":{"nm":"p","t":"baja:String","v":"***"}}`)
	if _, held := Recorded(ordinary); len(held) != 0 {
		t.Errorf("a text of three stars is held: %v", held)
	}
	copied := Carry(mustObject(t, `{"nm":"p","t":"baja:String","v":"***"}`),
		Node(loaded(t, `{"h":"1","s":[{"n":"statusPassword","s":[{"n":"value","v":"FAKE-v"}]}]}`), "statusPassword/value"))
	op := obj("nm", "s", "n", "banner", "b", copied)
	if _, held := Recorded(op); len(held) != 1 {
		t.Errorf("a copy of a masked value is not held: %v", held)
	}
}
