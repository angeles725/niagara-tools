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
	} {
		if got := SecretSlot(c.name, c.typ); got != c.want {
			t.Errorf("SecretSlot(%q, %v) = %v, want %v", c.name, c.typ, got, c.want)
		}
	}
}
