package writeops

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// superPermissions is the BPermissionsMap text of the map that grants every permission.
const superPermissions = "super"

// permissionLetters are the BPermissions letters in the order the station writes them.
const permissionLetters = "rwiRWI"

// parsePermissions checks a BPermissionsMap text on the client and returns it normalized: "super",
// the empty string, or index=letters entries joined by ';' (the grammar of BPermissionsMap's
// decode), each index a whole number >= 1 named once, each letter one of r w i R W I, the entries
// ordered by index and the letters in station order. The categories the indexes name are not
// checked: only the station knows them.
func parsePermissions(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" || text == superPermissions {
		return text, nil
	}
	type entry struct {
		index   int
		letters string
	}
	var entries []entry
	seen := map[int]bool{}
	for _, raw := range strings.Split(text, ";") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return "", plan.ToolError(msgPermsEmptyEntry)
		}
		index, letters, ok := strings.Cut(raw, "=")
		index, letters = strings.TrimSpace(index), strings.TrimSpace(letters)
		if !ok || strings.Contains(letters, "=") {
			return "", plan.ToolError(fmt.Sprintf(msgPermsEntry, pyjson.StrRepr(raw)))
		}
		n, err := strconv.ParseInt(index, 10, 32)
		if err != nil || n < 1 || strings.Trim(index, "0123456789") != "" {
			return "", plan.ToolError(fmt.Sprintf(msgPermsIndex, pyjson.StrRepr(raw)))
		}
		if letters == "" || strings.Trim(letters, permissionLetters) != "" {
			return "", plan.ToolError(fmt.Sprintf(msgPermsLetter, pyjson.StrRepr(raw)))
		}
		if seen[int(n)] {
			return "", plan.ToolError(fmt.Sprintf(msgPermsTwice, strconv.FormatInt(n, 10)))
		}
		seen[int(n)] = true
		var ordered strings.Builder
		for _, l := range permissionLetters {
			if strings.ContainsRune(letters, l) {
				ordered.WriteRune(l)
			}
		}
		entries = append(entries, entry{int(n), ordered.String()})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].index < entries[j].index })
	parts := make([]string, len(entries))
	for i, e := range entries {
		parts[i] = strconv.Itoa(e.index) + "=" + e.letters
	}
	return strings.Join(parts, ";"), nil
}
