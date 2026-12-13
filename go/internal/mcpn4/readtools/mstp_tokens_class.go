package readtools

import (
	"sort"
	"strings"
)

// classification is the lead the counters give: the class, the others that also matched, the counters
// it used and the groups it could not evaluate.
type classification struct {
	class       string
	also        []string
	used        map[string][2]float64 // counter -> first and second reading (second = first without a window)
	unevaluated []string
	reason      string
}

// classifyTokens applies the help page's table to the first reading (and the second, when there was
// a window): no_traffic_heard needs the node alone (solemaster 1) and nothing received (rxbytestotal
// flat over the window, or validframes 0 without one); the other groups need a rise of one of their
// counters over the window. A counter absent from a reading is skipped, never taken as 0.
func classifyTokens(first, second map[string]float64, windowed bool) classification {
	c := classification{used: map[string][2]float64{}}
	var matched []string
	if solo, ok := first["solemaster"]; ok && solo == 1 {
		switch {
		case windowed && has(first, "rxbytestotal") && has(second, "rxbytestotal"):
			c.used["rxbytestotal"], c.used["solemaster"] = [2]float64{first["rxbytestotal"], second["rxbytestotal"]}, [2]float64{solo, second["solemaster"]}
			if second["rxbytestotal"] == first["rxbytestotal"] {
				matched = append(matched, classQuiet)
			}
		case !windowed && has(first, "validframes"):
			c.used["validframes"], c.used["solemaster"] = [2]float64{first["validframes"], first["validframes"]}, [2]float64{solo, solo}
			if first["validframes"] == 0 {
				matched = append(matched, classQuiet)
			}
		}
	}
	for _, g := range tokenGroups {
		rose, seen := false, false
		for _, name := range g.counters {
			if !windowed || !has(first, name) || !has(second, name) {
				continue
			}
			seen = true
			c.used[name] = [2]float64{first[name], second[name]}
			rose = rose || second[name] != first[name]
		}
		switch {
		case !seen:
			c.unevaluated = append(c.unevaluated, g.class)
		case g.class == classRing && (risen(first, second, "pollstation") || risen(first, second, "nextstation")) &&
			risen(first, second, "retrytokencnt"):
			matched = append(matched, g.class)
		case g.class != classRing && rose:
			matched = append(matched, g.class)
		}
	}
	sort.Strings(c.unevaluated)
	switch {
	case len(matched) > 0:
		c.class = matched[0]
		if len(matched) > 1 {
			c.also = matched[1:]
		}
	case !windowed:
		c.class, c.reason = classNotMeas, tokensNeedWindow
	case len(c.unevaluated) > 0:
		c.class, c.reason = classNotMeas, "no counter was read for: "+strings.Join(c.unevaluated, ", ")
	default:
		c.class = classNone
	}
	return c
}

func has(m map[string]float64, name string) bool { _, ok := m[name]; return ok }

// risen is whether the counter was read twice and moved.
func risen(first, second map[string]float64, name string) bool {
	return has(first, name) && has(second, name) && first[name] != second[name]
}
