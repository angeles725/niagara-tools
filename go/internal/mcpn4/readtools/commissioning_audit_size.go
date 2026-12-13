package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// capacity answers trail_at_default_capacity: a source at the type default, 500 records and roll, with the
// window the trail covers when it is full (the span of its records). A source whose read failed, or whose
// capacity the station did not give in a form it understands, is not judged: it is named in not_read, and
// when no source could be judged the check is not checked.
func (a *auditTrail) capacity(c *commCheck) {
	judged, unread, unknownWindow, windows := 0, []any{}, []any{}, []any{}
	why := ""
	for _, spec := range trailSpecs {
		item := a.sources[spec.name]
		present, known := a.present(spec.name)
		switch {
		case !known:
			unread, why = append(unread, spec.name), firstText(why, a.why(spec.name))
		case !present:
		case get(item, "capacity") == nil:
			unread, why = append(unread, spec.name), firstText(why, fmt.Sprintf(whyAuditCapacity, spec.name))
		default:
			judged++
			f := a.finding(spec.name, "default_capacity")
			if f == nil {
				continue
			}
			fact := pyjson.Str(get(f, "detail"))
			hist, _ := get(item, "history").(*pyjson.Object)
			if w := a.finding(spec.name, "window"); w != nil {
				fact += fmt.Sprintf(factAuditWindow, get(w, "window"), get(w, "oldest"), get(w, "newest"))
				windows = append(windows, obj("source", spec.name, "window", get(w, "window"), "oldest", get(w, "oldest"),
					"newest", get(w, "newest")))
			} else if get(hist, "full") == nil {
				unknownWindow = append(unknownWindow, spec.name)
			}
			c.add(a.path(spec.name), spec.name, fact)
		}
	}
	if judged == 0 {
		if c.why = why; why == "" {
			c.why = whyAuditNoSource
		}
		return
	}
	for _, e := range []struct {
		key  string
		list []any
	}{{"windows", windows}, {"not_read", unread}, {"window_unknown", unknownWindow}} {
		if len(e.list) > 0 {
			c.extra = append(c.extra, e.key, e.list)
		}
	}
}
