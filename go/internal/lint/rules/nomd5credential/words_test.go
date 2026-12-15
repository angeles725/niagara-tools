package nomd5credential

import (
	"reflect"
	"testing"
)

func TestWords(t *testing.T) {
	for in, want := range map[string][]string{
		"userPin":      {"user", "pin"},
		"PINCode":      {"pin", "code"},
		"BPassword":    {"b", "password"},
		"PIN_CODE":     {"pin", "code"},
		"mapping":      {"mapping"},
		"Enter a PIN.": {"enter", "a", "pin"},
		"pin2fa":       {"pin", "fa"},
		"":             nil,
	} {
		if got := words(in); !reflect.DeepEqual(got, want) {
			t.Errorf("words(%q) = %q, want %q", in, got, want)
		}
	}
}
