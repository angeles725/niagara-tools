package readtools

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// n4_read_tags effective (#1312): per tag id, the tag a NEQL, a BQL hasTag or a Haystack export sees.
// When a component has a direct tag and a rule also implies the same id, the single-id lookup returns
// the direct one first (SmartTagSet.java:108-111, 4.14.0.162; the enumerate path of
// BComponentSpaceSessionHandler.java:699-713 does not drop the shadowed one, so both sets still hold
// it). The two existing sets are not changed; effective is built from them, with no further request.

const (
	sourceDirect  = "direct"
	sourceImplied = "implied"

	effectiveNoImplied = "the implied tags were not read, so effective holds the direct tags only: an implied tag, or one a direct tag hides, is missing"
)

// effectiveTags is the effective list of one n4_read_tags entry: each id once, direct first in slot
// order, then the implied ids no direct tag hides; a direct tag that hides an implied one carries
// that value as shadowed_implied.
func effectiveTags(entry *pyjson.Object) []any {
	implied := map[string]*pyjson.Object{}
	impliedList, _ := lookup(entry, sourceImplied).([]any)
	for _, raw := range impliedList {
		if tag, ok := raw.(*pyjson.Object); ok {
			if id, _ := lookup(tag, "id").(string); id != "" && implied[id] == nil {
				implied[id] = tag
			}
		}
	}
	out, seen := []any{}, map[string]bool{}
	directList, _ := lookup(entry, sourceDirect).([]any)
	for _, raw := range directList {
		tag, _ := raw.(*pyjson.Object)
		id, _ := lookup(tag, "id").(string)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		e := obj("id", id, "type", lookup(tag, "type"), "effective", obj("value", lookup(tag, "value"), "source", sourceDirect))
		if hidden := implied[id]; hidden != nil {
			e.Set("shadowed_implied", lookup(hidden, "value"))
		}
		out = append(out, e)
	}
	for _, raw := range impliedList {
		tag, _ := raw.(*pyjson.Object)
		id, _ := lookup(tag, "id").(string)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, obj("id", id, "type", lookup(tag, "type"), "effective", obj("value", lookup(tag, "value"), "source", sourceImplied)))
	}
	return out
}

// addEffective sets effective on a component entry, and effective_note when its implied tags
// were not read (not asked for, or the client cannot call the session handler).
func addEffective(entry *pyjson.Object) {
	entry.Set("effective", effectiveTags(entry))
	if lookup(entry, sourceImplied) == nil {
		entry.Set("effective_note", effectiveNoImplied)
	}
}
