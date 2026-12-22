package box

import "testing"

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
		{"statusPassword/value", "baja:String", true},
		{"net/statusPassword/value", nil, true},
		{"statusPassword/status", "baja:Status", false},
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
	} {
		if got := SecretSlot(c.name, c.typ); got != c.want {
			t.Errorf("SecretSlot(%q, %v) = %v, want %v", c.name, c.typ, got, c.want)
		}
	}
}
