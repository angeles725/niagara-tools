package readtools

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

func TestEmailAddressesReadsEveryListForm(t *testing.T) {
	got := emailAddresses(" a@x.com;b@y.org|Ops Team , Night Shift <c@z.mx>;;")
	if want := []string{"a@x.com", "b@y.org", "c@z.mx"}; !reflect.DeepEqual(got, want) {
		t.Errorf("addresses %q", got)
	}
	if got := emailAddresses(""); len(got) != 0 {
		t.Errorf("empty list %q", got)
	}
}

func TestCutSettingCutsLongTextByRunes(t *testing.T) {
	if got := cutSetting(strings.Repeat("é", 250)); len([]rune(got)) != settingMaxRunes+3 || !strings.HasSuffix(got, "...") {
		t.Errorf("cut to %d runes", len([]rune(got)))
	}
	if got := cutSetting("ops@plant.example"); got != "ops@plant.example" {
		t.Errorf("short text %q", got)
	}
}

func TestStationRecipientAllowlistHasNoSlotTheTypeLacks(t *testing.T) {
	// BStationRecipient declares transitions, routeAcks and remoteStation (#1212): a value under
	// lastFailureCause, status, persistent or retryInterval is not returned and is no delivery problem.
	out := pyjson.Repr(recipientAudit(slotNodes([3]string{"remoteStation", "baja:String", "Sup"},
		[3]string{"lastFailureCause", "baja:String", "SECRET-CAUSE"}, [3]string{"status", "baja:String", "{ok}"},
		[3]string{"persistent", "baja:Boolean", "true"}, [3]string{"retryInterval", "baja:RelTime", "60000"}), "alarm:StationRecipient"))
	if strings.Contains(out, "SECRET-CAUSE") || strings.Contains(out, "last delivery failed") || strings.Contains(out, "'status': '{ok}'") {
		t.Errorf("a slot the type lacks was read: %s", out)
	}
	if !strings.Contains(out, "'remoteStation': 'Sup'") || !strings.Contains(out, "'masked_slots': ['lastFailureCause', 'status', 'persistent', 'retryInterval']") {
		t.Errorf("audit %s", out)
	}
}
