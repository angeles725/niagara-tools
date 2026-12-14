package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The slots of a totalizer extension as n4_read_slots lists them: the load's own, then the declared ones the load left
// out at their type default (a 4.15.6.20 station sends only the slots that were set, so a totalizer made and never
// touched has none of them, #1223). The text of an entry is what the audit says: the flag names of a Status, else
// the value as the station wrote it.

// totSlots maps the slot names of the load of a component to their read_slots entries.
func (t *Tools) totSlots(nodes *pyjson.Object) (map[string]*pyjson.Object, error) {
	d := t.withDefaults(nodes, []string{""})
	list, err := listSlots(d.nodes, d, false)
	if err != nil {
		return nil, err
	}
	out := map[string]*pyjson.Object{}
	for _, e := range list {
		if entry, ok := e.(*pyjson.Object); ok {
			out[pyjson.Str(lookup(entry, "name"))] = entry
		}
	}
	return out, nil
}

// totText is the text of the first of names the component has, and whether one was found.
func totText(slots map[string]*pyjson.Object, names []string) (string, bool) {
	for _, name := range names {
		entry := slots[name]
		if entry == nil {
			continue
		}
		if flags, ok := lookup(entry, "status_flags").([]any); ok && lookup(entry, "type") == "baja:Status" {
			parts := make([]string, len(flags))
			for i, f := range flags {
				parts[i] = pyjson.Str(f)
			}
			return strings.Join(parts, ","), true
		}
		return valueText(lookup(entry, "value")), true
	}
	return "", false
}
