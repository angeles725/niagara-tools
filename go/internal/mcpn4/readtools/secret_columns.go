package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// maskSecretColumns masks each column whose slot in the select list (which names the columns of a
// localized station by position) or whose header (all "select *" has) names a secret.
func maskSecretColumns(query string, columns []string, rows []*pyjson.Object) {
	slots := bql.SelectedSlots(query)
	for i, column := range columns {
		header := strings.ReplaceAll(column, " ", "") // "Password History Length" is passwordHistoryLength
		if header != "" {
			header = strings.ToLower(header[:1]) + header[1:]
		}
		secret := box.SecretSlot(header, nil)
		if i < len(slots) {
			slot := strings.Fields(slots[i])[0] // without its alias
			secret = secret || box.SecretSlot(strings.ReplaceAll(slot, ".", "/"), nil)
		}
		if !secret {
			continue
		}
		for _, row := range rows {
			if v, ok := row.Get(column); ok && v != "" {
				row.Set(column, box.Masked)
			}
		}
	}
}
