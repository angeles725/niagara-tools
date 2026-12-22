package wsplacement

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

var (
	assign     = rx(`[A-Za-z_][A-Za-z0-9_]*[[:space:]]*=[^=][^;]*`)
	ident      = rx(`^[A-Za-z_][A-Za-z0-9_]*`)
	assignHead = rx(`^[A-Za-z_][A-Za-z0-9_]*[[:space:]]*=[[:space:]]*`)
	castNext   = rx(`^\([A-Za-z_][A-Za-z0-9_.<>]*\)[[:space:]]*[^[:space:]]`)
	castHead   = rx(`^\([A-Za-z_][A-Za-z0-9_.<>]*\)[[:space:]]*`)
	newType    = rx(`^new[[:space:]]+B[A-Z][A-Za-z0-9_]*`)
	newHead    = rx(`^new[[:space:]]+`)
	// value types that never get a wire-sheet glyph
	valueType = rx(`^(BStatus[A-Za-z0-9_]*|BWsAnnotation|BFacets|BOrd|BLink|BConversionLink|BAbsTime|BRelTime|BString|BDouble|BFloat|BInteger|BLong|BBoolean|BEnumRange|BFormat|BIcon|BNameMap)$`)
	factory   = rx(`^([A-Za-z_][A-Za-z0-9_.]*\.)?(create|newInstance|newCopy)[[:space:]]*\(`)
	openParen = rx(`[[:space:]]*\($`)
)

// locals maps every `<name> = [casts] <creation>` of the method to what it creates.
func locals(lines []string, widgets map[string]bool) map[string]string {
	made := map[string]string{}
	for _, t := range lines {
		for {
			loc := assign.FindStringIndex(t)
			if loc == nil {
				break
			}
			s := t[loc[0]:loc[1]]
			t = t[loc[1]:]
			if w := creates(stripCasts(s[len(assignHead.FindString(s)):]), widgets); w != "" {
				made[ident.FindString(s)] = w
			}
		}
	}
	return made
}

// stripCasts trims a and drops the leading `(Type)` casts that something follows.
func stripCasts(a string) string {
	a = linescan.Trimmed(a)
	for castNext.MatchString(a) {
		a = a[len(castHead.FindString(a)):]
	}
	return a
}

// creates is what a creation expression at the start of a creates, or "" when it is not one (a value
// type, one of the file's imported widget types or an array creation `new BFoo[n]` is not).
func creates(a string, widgets map[string]bool) string {
	if t := newType.FindString(a); t != "" {
		array := strings.HasPrefix(linescan.Trimmed(a[len(t):]), "[")
		t = t[len(newHead.FindString(t)):]
		if valueType.MatchString(t) || widgets[t] || array {
			return ""
		}
		return "new " + t + "()"
	}
	if t := factory.FindString(a); t != "" {
		return openParen.ReplaceAllString(t, "") + "(...)"
	}
	return ""
}
