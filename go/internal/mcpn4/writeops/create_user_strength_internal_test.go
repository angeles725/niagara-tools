package writeops

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The station's counting: Java char units (UTF-16), letters upper or lower case, digits, and every
// other unit a special character; a failure names the first rule that failed and its number.
func TestStrengthRuleCountsUTF16UnitsAndNamesTheFirstRuleThatFailed(t *testing.T) {
	rule := strengthRule{minLen: 6, maxLen: 8, lower: 1, upper: 1, digits: 1, special: 1}
	for _, c := range []struct {
		password, want string
	}{
		{"Ab1-xy", ""},
		{"Ab1-", "needs at least 6 characters"},
		{"Ab1-xyzzy", "may have at most 8 characters"},
		{"AB1-XY", "needs at least 1 lower case letters"},
		{"ab1-xy", "needs at least 1 upper case letters"},
		{"Ab--xy", "needs at least 1 digits"},
		{"Ab1xyz", "needs at least 1 special characters"},
		{"Ab1😀", "needs at least 6 characters"}, // an emoji is two units: 5 units here
		{"Ab1😀x", ""},                           // 6 units, the surrogate pair counting as special
	} {
		err := rule.check([]byte(c.password))
		switch {
		case c.want == "" && err != nil, c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%q: %v, want %q", c.password, err, c.want)
		}
		if err != nil && strings.Contains(err.Error(), c.password) {
			t.Errorf("%q: the refusal shows the password: %v", c.password, err)
		}
	}
}

func TestParseStrengthTakesDefaultsForOmittedSlotsAndRefusesWhatItDoesNotKnow(t *testing.T) {
	kids := pyjson.NewObject()
	if rule, err := parseStrength(kids); err != nil || rule != defaultStrength {
		t.Errorf("empty: %v %v", rule, err)
	}
	for _, c := range []struct{ name, value string }{{"minimumLength", "x"}, {"minimumLength", "-1"}, {"bogus", "1"}} {
		kids = pyjson.NewObject()
		kids.Set(c.name, obj("t", "baja:Integer", "v", c.value))
		if _, err := parseStrength(kids); err == nil {
			t.Errorf("%s=%s was accepted", c.name, c.value)
		}
	}
}
