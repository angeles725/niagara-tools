package readtools

import (
	"math"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The numbers of a health snapshot: every numeric leaf of the health sections, keyed by its
// dotted path ("engine.scan.average_ms"). A list of objects is keyed by each item's name or type
// ("capacity.Points.used"); any other list, and every text, boolean or null, is left out. A value
// the station did not give is absent, never 0.

// healthValue is one number as read: a whole number or a float, so a diff keeps the kind.
type healthValue struct {
	f     float64
	whole bool
}

func (v healthValue) json() any {
	if v.whole {
		return int64(v.f)
	}
	return v.f
}

// healthValues are the numbers of a snapshot in the order they were read.
type healthValues struct {
	keys []string
	by   map[string]healthValue
}

func newHealthValues() *healthValues { return &healthValues{by: map[string]healthValue{}} }

func (h *healthValues) set(key string, v healthValue) {
	if _, taken := h.by[key]; !taken {
		h.keys = append(h.keys, key)
	}
	h.by[key] = v
}

// skippedKeys are numbers of a section that are no health figure: an argument echoed back, and a
// countdown to a date, which changes with the day.
var skippedKeys = map[string]bool{"expiry_warn_days": true, "days_left": true, "elapsed_ms": true}

// skippedPaths are sections left out whole: the platform's cpu and memory repeat the system
// section's numbers (each would count twice in a diff), and the engine hogs are a top list whose
// members change from one read to the next, so a number of one would be read as a change of another.
var skippedPaths = map[string]bool{"platform.cpu": true, "platform.memory": true, "engine.hogs": true}

// cumulativeKeys are the last parts of a key whose number only grows until the station restarts.
var cumulativeKeys = map[string]bool{"scan_count": true, "total_started": true, "total_count": true, "total_time_ms": true}

// isCumulative reports whether the number at key only grows until a restart: the engine's scan
// count, the thread and hog totals, and the used count of a capacity resource.
func isCumulative(key string) bool {
	last := key[strings.LastIndex(key, ".")+1:]
	return cumulativeKeys[last] || (strings.HasPrefix(key, "capacity.") && last == "used")
}

// addNumbers adds the numeric leaves of v under prefix.
func (h *healthValues) addNumbers(prefix string, v any) {
	switch x := v.(type) {
	case *pyjson.Object:
		for _, k := range x.Keys() {
			if child, _ := x.Get(k); !skippedKeys[k] && !skippedPaths[prefix+"."+k] {
				h.addNumbers(prefix+"."+k, child)
			}
		}
	case []any:
		for _, item := range x {
			o, ok := item.(*pyjson.Object)
			if !ok {
				continue
			}
			id, _ := lookup(o, "name").(string)
			if id == "" {
				id, _ = lookup(o, "type").(string)
			}
			if id != "" {
				h.addNumbers(prefix+"."+id, o)
			}
		}
	case int:
		h.set(prefix, healthValue{float64(x), true})
	case int64:
		h.set(prefix, healthValue{float64(x), true})
	case float64:
		if !math.IsNaN(x) && !math.IsInf(x, 0) {
			h.set(prefix, healthValue{x, false})
		}
	case pyjson.Number:
		if f, err := x.Float64(); err == nil {
			h.set(prefix, healthValue{f, !x.IsFloat()})
		}
	}
}

// addSystem adds the system section's numbers; a CPU usage of -1 is the declared default, not a reading.
func (h *healthValues) addSystem(system *pyjson.Object) {
	for _, k := range system.Keys() {
		v, _ := system.Get(k)
		if (k == cpuSlots[0] || k == cpuSlots[1]) && v == -1 {
			continue
		}
		h.addNumbers("system."+k, v)
	}
}
