package lexiconascii

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// typeKeyed are the suffixes a `<Type>.<suffix>` key legitimately carries: the type display name
// (NTypeInfo.java:178) and the per-type command keys documented in types/wb-widgets.md (`<TypeName>.icon`, and the
// four `keyBase.*` keys a Command reads). Any other suffix after an upper-case first segment names a slot.
var typeKeyed = map[string]bool{
	"displayName": true, "icon": true, "label": true, "accelerator": true, "description": true,
}

// dottedKeys is LA9: one finding per `<Type>.<slot>` key. Niagara resolves a slot's display name with the bare
// slot name in the declaring module's lexicon (NSlot.java:39-55), so such a key is never read and the slot shows
// its toFriendly name (types/lexicon.md § 1). A key is judged only when it has exactly one dot, an upper-case first
// letter (a type name) and a suffix outside typeKeyed: lower-case dotted keys (`help.guide.base`,
// `networkComm.purpose`) are not type-keyed and pass. Comment lines and the continuation lines of a value are not
// keys.
func dottedKeys(lines []string) []lint.Finding {
	var out []lint.Finding
	cont := false
	for i, raw := range lines {
		ln := strings.TrimRight(raw, "\r")
		wasCont := cont
		cont = endsInContinuation(ln)
		if wasCont {
			continue
		}
		ln = strings.TrimLeft(ln, " \t\f")
		if ln == "" || ln[0] == '#' || ln[0] == '!' {
			cont = false // a comment or blank line never continues
			continue
		}
		key := propKey(ln)
		dot := strings.IndexByte(key, '.')
		if dot < 1 || dot != strings.LastIndexByte(key, '.') || dot == len(key)-1 {
			continue
		}
		typ, slot := key[:dot], key[dot+1:]
		if typ[0] < 'A' || typ[0] > 'Z' || typeKeyed[slot] || !identifier(typ) || !identifier(slot) {
			continue
		}
		out = append(out, lint.Finding{Line: i + 1, Msg: "dotted key " + key + ": never read, a slot display name is the bare key " + slot + "="})
	}
	return out
}

// propKey is the key of a java.util.Properties line (already left-trimmed): up to the first unescaped '=', ':' or
// white space.
func propKey(ln string) string {
	for i := 0; i < len(ln); i++ {
		switch ln[i] {
		case '\\':
			i++
		case '=', ':', ' ', '\t', '\f':
			return ln[:i]
		}
	}
	return ln
}

// endsInContinuation reports an odd number of trailing backslashes: the value goes on the next line.
func endsInContinuation(ln string) bool {
	n := 0
	for i := len(ln) - 1; i >= 0 && ln[i] == '\\'; i-- {
		n++
	}
	return n%2 == 1
}

// identifier is a Java-style name: letters, digits, '_' and '$'.
func identifier(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '$') {
			return false
		}
	}
	return s != ""
}
