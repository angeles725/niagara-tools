package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/schedule"
)

// expiredAdded are the names of the special events and dates the call adds although they ended
// before today (allow_expired true): the station's cleanupExpiredEvents deletes such an event
// right after a write when it is on.
func expiredAdded(args *pyjson.Object) []string {
	if get(args, "allow_expired") != true {
		return nil
	}
	var names []string
	for _, arg := range []string{"add_special_event", "add_date"} {
		list, _ := get(args, arg).([]any)
		for _, item := range list {
			o, ok := item.(*pyjson.Object)
			if !ok {
				continue
			}
			kind, _ := get(o, "kind").(string)
			rule, _ := get(o, "rule").(*pyjson.Object)
			if name, _ := get(o, "name").(string); name != "" && schedule.Expired(kind, rule, today()) {
				names = append(names, name)
			}
		}
	}
	return names
}

// cleanupOn is the schedule's cleanupExpiredEvents slot; false when it cannot be read (the tool
// then claims nothing about a deletion).
func cleanupOn(s *scheduleState) bool {
	on, err := schedule.CleanupExpired(s.nodes, s.def)
	return err == nil && on
}

// removedByCleanup are the expired events the call added that the read-back no longer finds, when
// cleanup is on and they are the only difference between what was requested and what was read: the
// station deleted them, which is not a mismatch of the write. nil otherwise.
func removedByCleanup(args *pyjson.Object, s *scheduleState, want, observed *pyjson.Object) []any {
	names := expiredAdded(args)
	if len(names) == 0 || !cleanupOn(s) {
		return nil
	}
	var gone []any
	rest := pyjson.NewObject()
	for _, k := range want.Keys() {
		v, _ := want.Get(k)
		if list, ok := v.([]any); ok && (k == "special_events" || k == "dates") {
			seen, _ := observed.Get(k)
			kept := []any{}
			for _, e := range list {
				name := pyjson.Str(get(e.(*pyjson.Object), "name"))
				if nameIn(names, name) && !listed(seen, name) {
					gone = append(gone, name)
					continue
				}
				kept = append(kept, e)
			}
			v = kept
		}
		rest.Set(k, v)
	}
	if len(gone) == 0 || canonicalText(rest) != canonicalText(observed) {
		return nil
	}
	return gone
}

// listed is whether a list of named objects holds name.
func listed(v any, name string) bool {
	list, _ := v.([]any)
	for _, e := range list {
		if o, ok := e.(*pyjson.Object); ok && get(o, "name") == name {
			return true
		}
	}
	return false
}

func nameIn(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func joinQuoted(names []string) string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = pyjson.StrRepr(n)
	}
	return strings.Join(quoted, ", ")
}
