package writeops

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// strengthRule is the station's password strength rule of a scheme: BPasswordStrength's six ints
// (globalPasswordConfiguration/passwordStrength of a password scheme).
type strengthRule struct{ minLen, maxLen, lower, upper, digits, special int }

// defaultStrength is BPasswordStrength's default: minimum length 10, maximum 64, one lower case
// letter, one upper case letter, one digit, no special character.
var defaultStrength = strengthRule{minLen: 10, maxLen: 64, lower: 1, upper: 1, digits: 1}

// strengthSlots are the slots of the rule: the getters the station's own login page reads.
var strengthSlots = map[string]func(r *strengthRule) *int{
	"minimumLength":    func(r *strengthRule) *int { return &r.minLen },
	"maximumLength":    func(r *strengthRule) *int { return &r.maxLen },
	"minimumLowerCase": func(r *strengthRule) *int { return &r.lower },
	"minimumUpperCase": func(r *strengthRule) *int { return &r.upper },
	"minimumDigits":    func(r *strengthRule) *int { return &r.digits },
	"minimumSpecial":   func(r *strengthRule) *int { return &r.special },
}

// parseStrength reads the rule from the loaded children of passwordStrength: a slot the load
// omits is at its default, a slot it holds must be a whole number and one of the six.
func parseStrength(kids *pyjson.Object) (strengthRule, error) {
	rule := defaultStrength
	for _, name := range kids.Keys() {
		field, ok := strengthSlots[name]
		if !ok {
			return rule, fmt.Errorf("it holds a slot %s the kit does not know", pyjson.StrRepr(name))
		}
		n, err := strconv.Atoi(strings.TrimSpace(pyjson.Str(box.ChildValue(kids, name, ""))))
		if err != nil || n < 0 {
			return rule, fmt.Errorf("slot %s is not a whole number", name)
		}
		*field(&rule) = n
	}
	return rule, nil
}

// object is the rule as the dry run shows it.
func (r strengthRule) object() *pyjson.Object {
	return obj("minimum_length", r.minLen, "maximum_length", r.maxLen, "minimum_lower_case", r.lower,
		"minimum_upper_case", r.upper, "minimum_digits", r.digits, "minimum_special", r.special)
}

// check tests the password with the station's counting (BPasswordStrength.isPasswordValid): Java
// char units (UTF-16); a letter is upper case when Character.isUpperCase says so and lower case
// otherwise (a CJK letter and a title case letter are lower case), then digits, and every other
// unit is special. A failure names the first rule that failed and the number it requires, never
// the password.
func (r strengthRule) check(password []byte) error {
	var lower, upper, digits, special int
	units := utf16.Encode([]rune(string(password)))
	for _, u := range units {
		switch c := rune(u); {
		case unicode.IsLetter(c) && unicode.IsUpper(c):
			upper++
		case unicode.IsLetter(c):
			lower++
		case unicode.IsDigit(c):
			digits++
		default:
			special++
		}
	}
	for _, f := range []struct {
		failed bool
		text   string
		n      int
	}{{len(units) < r.minLen, msgPwMin, r.minLen}, {len(units) > r.maxLen, msgPwMax, r.maxLen},
		{lower < r.lower, msgPwLower, r.lower}, {upper < r.upper, msgPwUpper, r.upper},
		{digits < r.digits, msgPwDigits, r.digits}, {special < r.special, msgPwSpecial, r.special}} {
		if f.failed {
			return plan.ToolError(fmt.Sprintf(f.text, f.n))
		}
	}
	return nil
}
