package readtools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// timeoutWarnings is the warning when one unanswered request costs more than the network's fast or
// normal poll rate: the rates of its own poll scheduler when poll=true read them, else the defaults.
func timeoutWarnings(entry *pyjson.Object, oneMs any) []any {
	cost, ok := number(oneMs)
	if !ok {
		return []any{}
	}
	fast, normal, own := pollRatesOf(entry)
	var above []string
	if cost > fast {
		above = append(above, "fast rate ("+secText(fast)+" s)")
	}
	if cost > normal {
		above = append(above, "normal rate ("+secText(normal)+" s)")
	}
	if len(above) == 0 {
		return []any{}
	}
	basis := timeoutsDefaults
	if own {
		basis = timeoutsOwn
	}
	return []any{fmt.Sprintf("one unanswered request costs %s s, above the %s of this network (%s): a poll bucket "+
		"cannot keep its rate while a device does not answer", secText(cost), strings.Join(above, " and the "), basis)}
}

func secText(ms float64) string { return strconv.FormatFloat(ms/1000, 'f', -1, 64) }

// pollRatesOf is the smallest fast and normal rate (ms) of the poll schedulers poll=true read below the
// network, own true; else the defaults.
func pollRatesOf(entry *pyjson.Object) (fast, normal float64, own bool) {
	fast, normal = defaultFastRateMs, defaultNormalRateMs
	polls, _ := lookup(entry, "poll").([]any)
	foundFast, foundNormal := false, false
	for _, p := range polls {
		cycles, _ := lookup(p.(*pyjson.Object), "cycles").(*pyjson.Object)
		for _, g := range []struct {
			name string
			into *float64
			seen *bool
		}{{"fast", &fast, &foundFast}, {"normal", &normal, &foundNormal}} {
			group, _ := lookup(cycles, g.name).(*pyjson.Object)
			if v, ok := number(lookup(group, "rate_ms")); ok && (!*g.seen || v < *g.into) {
				*g.into, *g.seen = v, true
			}
		}
	}
	if !foundFast || !foundNormal {
		return defaultFastRateMs, defaultNormalRateMs, false
	}
	return fast, normal, true
}
