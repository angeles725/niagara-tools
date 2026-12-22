package writeops

import (
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The effective duration of an override (#1186). WritableSupport.override (control-rt :225-233) cuts a
// request of 0 or above the limit to the limit when that is above 0; with no limit a request of 0 is
// permanent. The limit is the point's own maxOverrideDuration facet and, only when the point has none,
// the one on the station's sysInfo facets (getMaxOverrideDuration, :294-326); an exception there leaves
// it at 0. A limit this tool cannot read is reported as unknown, never guessed.
const (
	stationRoot    = "station:|slot:/"
	limitFacet     = "maxOverrideDuration"
	fromPoint      = "the point's facets"
	fromStation    = "the station's sysInfo facets"
	msgLimitUnread = "the maxOverrideDuration limit could not be read (the point's facets, then the station's sysInfo facets): " +
		"the effective duration is unknown (requested %s ms); the station cuts a request of 0 or above the limit to it"
)

// durationPlan is what a dry run says the station will apply: the request and, when the limit was
// readable, the effective duration in ms (0 = no expiry).
type durationPlan struct {
	requested, effective int64
	known                bool
}

// overrideLimit is the limit the station applies to this point's override in ms and where it comes
// from; known is false when it cannot be read.
func overrideLimit(c plan.Client, nodes *pyjson.Object) (ms int64, from string, known bool) {
	if ms, found, ok := box.FacetMs(box.TextOf(nodes, "facets"), limitFacet); found {
		return ms, fromPoint, ok
	}
	st, err := c.LoadTree(stationRoot, 1, box.LoadOptions{})
	if err != nil {
		return 0, "", false
	}
	ms, found, ok := box.FacetMs(box.TextOf(st, "sysInfo"), limitFacet)
	return ms, fromStation, ok || !found
}

// overrideDuration is the dry-run note of an override of ms (the duration_ms asked, "" for none) and the
// plan the read-back checks the station's overrideExpiration against.
func overrideDuration(c plan.Client, nodes *pyjson.Object, ms string) (*durationPlan, []any) {
	req, _ := strconv.ParseInt(ms0(ms), 10, 64)
	limit, from, known := overrideLimit(c, nodes)
	if !known {
		return &durationPlan{requested: req}, []any{strings.Replace(msgLimitUnread, "%s", strconv.FormatInt(req, 10), 1)}
	}
	dp := &durationPlan{requested: req, effective: req, known: true}
	if limit == 0 {
		if req == 0 {
			return dp, []any{msgOverrideNoExpiry}
		}
		return dp, []any{"the override lasts " + ms + " ms (effective " + ms + " ms: no maxOverrideDuration limit applies) and then the point returns to auto"}
	}
	how := "as requested"
	switch {
	case req == 0:
		dp.effective, how = limit, "a request of 0 takes the limit"
	case req > limit:
		dp.effective, how = limit, "clamped to the limit"
	}
	return dp, []any{"override duration: requested " + ms0(ms) + " ms, maxOverrideDuration " + strconv.FormatInt(limit, 10) + " ms (from " +
		from + "), effective " + strconv.FormatInt(dp.effective, 10) + " ms (" + how + "); the point then returns to auto"}
}
