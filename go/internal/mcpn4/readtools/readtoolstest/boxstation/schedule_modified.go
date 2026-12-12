package boxstation

import (
	"strings"
	"time"
)

// stampLayout is how the station writes a BAbsTime.
const stampLayout = "2006-01-02T15:04:05.000Z07:00"

// touchSchedule is what a station does after a syncTo op reaches a schedule: BAbstractSchedule's
// child-change hook runs modified(), which sets the lastModified slot of the schedule (the nearest
// ancestor of the target, or the target itself, that is a schedule: component with one) to the
// clock time. The time never goes back, so two ops in the same millisecond still move it.
func (st *Station) touchSchedule(op map[string]any) {
	h, _ := op["h"].(string)
	chain := pathTo(st.root, st.byHandle[h])
	for i := len(chain) - 1; i >= 0; i-- {
		n := chain[i]
		if !strings.HasPrefix(n.Type, "schedule:") {
			continue
		}
		if lm := n.Child("lastModified"); lm != nil && lm.Type == "baja:AbsTime" {
			next := time.Now()
			if old, err := time.Parse(stampLayout, valueText(lm.Value)); err == nil && !next.After(old) {
				next = old.Add(time.Millisecond)
			}
			lm.Value = next.Format(stampLayout)
			return
		}
	}
}

func valueText(v any) string {
	s, _ := v.(string)
	return s
}

// pathTo is the nodes from from down to target, nil when target is not below from.
func pathTo(from, target *Node) []*Node {
	if from == nil || target == nil {
		return nil
	}
	if from == target {
		return []*Node{from}
	}
	for _, c := range from.Children {
		if rest := pathTo(c, target); rest != nil {
			return append([]*Node{from}, rest...)
		}
	}
	return nil
}
