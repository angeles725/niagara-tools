package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
)

// The findings of n4_totalizer_audit, in this order: rollover_set_on_totalizer_history, stale_is_integrated,
// never_reset (information only), each in the order the totalizers were listed.

const (
	totFactRollover = "a history logs a total of %s and its facets specify a Min or Max rollover (%s): a reset of the total, or a " +
		"restore of an older saved total, reads as a large positive delta, a false spike (%s, HS/DeltaCursor.java:105-114, inferred, not run); " +
		"check it: a field meter that really wraps may need the rollover"
	totFactStale = "its invalid flags (%s) do not include stale, so a stale input is integrated as if it were good (%s, " +
		"C/BNumericTotalizerExt.java:362, :410-412)"
	totFactNever = "no reset time is held: the total has never been reset (information only, %s)"
)

func (r *totRun) judge() {
	for _, h := range r.hist {
		if h.rollover == true {
			r.findings = append(r.findings, obj("finding", "rollover_set_on_totalizer_history", "severity", "check", "ord", h.ord,
				"totalizer", "station:|slot:"+h.totalizer, "fact", fmt.Sprintf(totFactRollover, "station:|slot:"+h.totalizer, h.facets, totBlock)))
		}
	}
	for _, it := range r.items {
		if it.kind == "numeric" && it.flags != nil && !strings.Contains(strings.ToLower(*it.flags), "stale") {
			r.findings = append(r.findings, obj("finding", "stale_is_integrated", "severity", "check", "ord", "station:|slot:"+it.path,
				"fact", fmt.Sprintf(totFactStale, *it.flags, totBlock)))
		}
	}
	for _, it := range r.items {
		if it.reset != nil && bql.IsoOrNull(strings.TrimSpace(*it.reset)) == nil {
			r.findings = append(r.findings, obj("finding", "never_reset", "severity", "information", "ord", "station:|slot:"+it.path,
				"fact", fmt.Sprintf(totFactNever, totBlock)))
		}
	}
}
