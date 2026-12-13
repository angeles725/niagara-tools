package readtools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The permissions maps of the roles, as n4_users_audit permissions_on reads them (#1273).

// parsePermsMap reads a permissions map text, "index=letters" entries joined by ';': the letters of each category.
func parsePermsMap(text string) (map[int]string, error) {
	out := map[int]string{}
	for _, entry := range strings.FieldsFunc(text, func(r rune) bool { return r == ';' || r == ',' }) {
		index, letters, ok := strings.Cut(strings.TrimSpace(entry), "=")
		n, err := strconv.Atoi(strings.TrimSpace(index))
		if !ok || err != nil || strings.Trim(strings.TrimSpace(letters), permLetters) != "" {
			return nil, fmt.Errorf("the permissions map %s is not index=letters entries", pyjson.StrRepr(text))
		}
		out[n] += strings.TrimSpace(letters)
	}
	return out, nil
}

// readRoleMap is the enabled flag and permissions map of the role whose slots are kids.
func readRoleMap(kids *pyjson.Object) roleMap {
	r := roleMap{enabled: box.ChildValue(kids, "enabled", "true") != "false", byCategory: map[int]string{}}
	text, ok := box.ChildValue(kids, "permissions", "").(string)
	if !ok {
		r.bad = true
		return r
	}
	m, err := parsePermsMap(strings.TrimSpace(text))
	if text != "super" && err != nil {
		r.bad = true
		return r
	}
	if text != "super" {
		r.byCategory = m
	}
	return r
}
