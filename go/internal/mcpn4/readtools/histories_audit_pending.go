package readtools

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf16"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
)

// n4_histories_audit pending_rename (#1294): after a point is renamed its history extension keeps the
// stored history id until the extension next starts, so a history id and the historyName pattern can
// disagree for a long time. The audit resolves the patterns it can compute (literals, %parent.name%,
// %parent.parent.name%, %name%) from the extension's own slot path and compares them with the stored id;
// any other pattern is listed as unresolvable, never guessed.

// escapeRe is one $xx or $uxxxx escape of a slot name.
var escapeRe = regexp.MustCompile(`\$(?:u[0-9A-Fa-f]{4}|[0-9A-Fa-f]{2})`)

// pendingRenames fills pending_rename and unresolvable from the extensions that hold a history id.
func (r *haRun) pendingRenames(exts []histExt) {
	for _, e := range exts {
		station, stored, ok := splitHistoryId(e.id)
		if !ok {
			continue // no stored id (never registered) or not /<station>/<name>: nothing to compare
		}
		if e.pattern == "" {
			r.notAnswered["history_name"]++
			continue
		}
		name, ok := resolveHistoryName(e.pattern, e.path)
		if !ok {
			r.lists["unresolvable"] = append(r.lists["unresolvable"],
				obj("ext", e.path, "stored_id", e.id, "pattern", e.pattern))
			continue
		}
		if sameHistoryName(stored, name) {
			continue
		}
		r.lists["pending_rename"] = append(r.lists["pending_rename"], obj("ext", e.path, "stored_id", e.id,
			"resolved_id", "/"+station+"/"+name, "trigger", haPendingTrigger, "deferred", e.enabled == false))
	}
}

// splitHistoryId is the station and the name of /<station>/<name>.
func splitHistoryId(id string) (station, name string, ok bool) {
	parts := strings.Split(id, "/")
	if len(parts) != 3 || parts[0] != "" || parts[1] == "" || parts[2] == "" {
		return "", "", false
	}
	return parts[1], parts[2], true
}

// sameHistoryName is whether the stored name is the resolved one.
func sameHistoryName(stored, resolved string) bool {
	return lowerEscapes(stored) == lowerEscapes(resolved)
}

// lowerEscapes spells every $xx escape in lower case, as the station writes them.
func lowerEscapes(name string) string {
	return escapeRe.ReplaceAllStringFunc(name, strings.ToLower)
}

// historyNameLevels are the tokens of a historyName pattern the audit computes, by how many levels above
// the extension the name is taken from (0 is the extension itself).
var historyNameLevels = map[string]int{"name": 0, "parent.name": 1, "parent.parent.name": 2}

// resolveHistoryName is the history name the pattern gives for the extension at extPath. Names taken from
// the slot path are already in slot-name form; the literals are escaped. ok is false for a pattern with
// another token, an unclosed %, or a token that reaches above the station.
func resolveHistoryName(pattern, extPath string) (string, bool) {
	slot, err := bql.BaseSlot(extPath)
	if err != nil {
		return "", false
	}
	segs := strings.Split(strings.TrimPrefix(slot, "/"), "/")
	var out strings.Builder
	for i := 0; i < len(pattern); {
		if pattern[i] != '%' {
			c := []rune(pattern[i:])[0]
			out.WriteString(escapeSlotRune(c, out.Len() == 0))
			i += len(string(c))
			continue
		}
		end := strings.IndexByte(pattern[i+1:], '%')
		if end < 0 {
			return "", false
		}
		levels, known := historyNameLevels[pattern[i+1:i+1+end]]
		at := len(segs) - 1 - levels
		if !known || at < 0 || segs[at] == "" {
			return "", false
		}
		out.WriteString(segs[at])
		i += end + 2
	}
	return out.String(), out.Len() > 0
}

// escapeSlotRune is c as it stands in a slot name: a letter (a digit or _ after the first character)
// stays, anything else becomes $xx or $uxxxx.
func escapeSlotRune(c rune, first bool) string {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', !first && (c >= '0' && c <= '9' || c == '_'):
		return string(c)
	case c < 0x80:
		return fmt.Sprintf("$%02x", c)
	}
	var b strings.Builder
	for _, u := range utf16.Encode([]rune{c}) {
		fmt.Fprintf(&b, "$u%04x", u)
	}
	return b.String()
}
