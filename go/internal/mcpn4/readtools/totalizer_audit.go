package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_totalizer_audit (#1223): every totalizer extension with its totals, the time of its last reset and, for a
// numeric one, its invalid-value flags, and whether a history that logs one of its totals has a Min or Max
// rollover specified. A numeric total loses the time since the last save on a power cut and is reset when the
// interval changes (BNumericTotalizerExt.java:177, :425-430); a history that reads a total with a rollover set
// turns every reset into a false spike (HS/DeltaCursor.java:105-114, inferred, not run: block 1478 §1478.4).
// Read-only: two BQL (one per type), one link scan, one load per totalizer and per fed point (capped at limit);
// a type that answers no rows is count 0, a read that fails is not_checked, a slot the station does not answer
// is null with a note. Nothing is reset or written. No plan, no token, nothing journaled.

const (
	totDefaultLimit = 100
	totLinkDepth    = 3
	totBlock        = "block 1478 §1478.4"
	totNote         = "A field meter that really wraps may need its rollover: a rollover finding says check, not that the rollover " +
		"is wrong. Histories are found through the links from a totalizer into a point (%d level(s) below the base) and " +
		"that point's history extensions; the loss window of an unsaved total is not read here. Totals and findings cover the " +
		"first limit totalizers of each type."
	totLiveCheck = "Read on a 4.15.6.20 station (#1223): the slots are total, timeOfTotalReset, totalizationInterval and " +
		"invalidValueFlags (numeric); changeOfStateCount, elapsedActiveTime, eaTimeUpdateInterval, timeOfStateCountReset and " +
		"timeOfActiveTimeReset (discrete); a slot at its default is read from the type contract. Not seen: a history " +
		"extension's valueFacets with min and max keys, and a total that was reset."
)

// totKind is one totalizer type and the slots read from each of its extensions: reply key to the slot names
// tried in order (the first one the station returns is used).
type totKind struct {
	name, typ string
	fields    [][2]any // reply key, []string of candidate slot names
	totals    []string // slots collected into totals
}

var totKinds = []totKind{
	{"numeric", "control:NumericTotalizerExt", [][2]any{{"total", []string{"total"}},
		{"last_reset", []string{"timeOfTotalReset"}}, {"interval", []string{"totalizationInterval"}},
		{"invalid_flags", []string{"invalidValueFlags"}}}, nil},
	{"discrete", "control:DiscreteTotalizerExt", [][2]any{{"ea_time_update_interval", []string{"eaTimeUpdateInterval"}},
		{"state_count_reset", []string{"timeOfStateCountReset"}}, {"active_time_reset", []string{"timeOfActiveTimeReset"}}},
		[]string{"elapsedActiveTime", "changeOfStateCount"}},
}

// TotalizerAudit is n4_totalizer_audit.
func (t *Tools) TotalizerAudit(args *pyjson.Object) (*pyjson.Object, error) {
	base := strArg(args, "base", RootOrd)
	slot, err := bql.BaseSlot(base)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	limit, scope := intArg(args, "limit", totDefaultLimit), bql.StationSlot+slot
	r := &totRun{t: t, limit: limit, byPath: map[string]*totItem{}}
	kinds, unchecked := pyjson.NewObject(), []any{}
	for _, k := range totKinds {
		view, err := r.read(scope, k)
		if err != nil {
			return nil, err
		}
		kinds.Set(k.name, view)
		if lookup(view, "status") == notChecked {
			unchecked = append(unchecked, k.name)
		}
	}
	histories, err := r.histories(scope)
	if err != nil {
		return nil, err
	}
	if lookup(histories, "status") == notChecked {
		unchecked = append(unchecked, "histories")
	}
	r.judge()
	t.recordRead("n4_totalizer_audit", "base", args, len(r.items))
	return obj("base", base, "status", "ok", "totalizers", kinds, "histories", histories,
		"findings", itemGroup(r.findings, limit, false), "not_checked", unchecked, "note", fmt.Sprintf(totNote, totLinkDepth),
		"live_check", totLiveCheck), nil
}
