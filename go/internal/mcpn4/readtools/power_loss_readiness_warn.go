package readtools

import (
	"fmt"
	"math"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The warnings of n4_power_loss_readiness: each is a fact of the slots read, with the source line of
// the rule it applies. A slot the station did not return makes no warning, never a guessed one.

// plWarning is one warning.
func plWarning(id, text, source string) *pyjson.Object {
	return obj("id", id, "text", text, "source", source)
}

const plStorageLimit = 75.0 // the service forces a station save near 75 % of its store (BDataRecoveryService.java:796)

// plWarnings are the warnings of the slot values; storageCap (nil when not given) is the store size
// persistentStorageSize is compared with, which the load does not carry. It also sets storage_percent.
func plWarnings(slots *pyjson.Object, storageCap any, out *pyjson.Object) []any {
	list := []any{}
	if status, _ := lookup(slots, "dataRecoveryStatus").(string); strings.TrimSpace(status) != "" && !strings.EqualFold(strings.TrimSpace(status), "ready") {
		text := fmt.Sprintf("dataRecoveryStatus is %q, not Ready: changes are not being recorded for replay after a power cut", status)
		if lookup(slots, "enabled") == false {
			text += " (the service is disabled)"
		}
		list = append(list, plWarning("status_not_ready", text, plSource+":210-232"))
	}
	if lookup(slots, "alertOnReplay") == false {
		list = append(list, plWarning("alert_on_replay_off", "alertOnReplay is false: after a power cut the recovered changes are replayed "+
			"without the Data Recovery Replay alert, so nobody is told; it must be set before the cut", plSource+":661-670"))
	}
	if lookup(slots, "tooManySaves") == true {
		list = append(list, plWarning("too_many_saves", fmt.Sprintf("tooManySaves is true: the station saved more often than stationSaveLimit "+
			"allows (%v; default 3 saves in 15 minutes) and the service set a station fault", lookup(slots, "stationSaveLimit")), plSource+":228, :231, :2370-2387"))
	}
	if w := plStorage(slots, storageCap, out); w != nil {
		list = append(list, w)
	}
	return list
}

// plStorage sets storage_percent (null with a note when the size or the cap is not known) and returns the warning when the store is
// above plStorageLimit percent of the cap.
func plStorage(slots *pyjson.Object, storageCap any, out *pyjson.Object) *pyjson.Object {
	size, hasSize := lookup(slots, "persistentStorageSize").(int64)
	limit, hasCap := storageCap.(int)
	switch {
	case !hasSize:
		setItem(out, "storage_percent", nil, "persistentStorageSize was not returned as a whole number, so no percentage is made")
	case !hasCap || limit <= 0:
		setItem(out, "storage_percent", nil, "a load carries no cap for persistentStorageSize (a slot's facets are not in it): give storage_cap, "+
			"the store size in the slot's own unit, to compare it with the 75 % at which the service forces a station save")
	default:
		pct := math.Round(float64(size)/float64(limit)*1000) / 10
		out.Set("storage_percent", pct)
		if pct > plStorageLimit {
			return plWarning("storage_near_limit", fmt.Sprintf("persistentStorageSize %d is %.1f %% of the cap %d, above %.0f %%: the service "+
				"forces a station save near that mark, so saves come early", size, pct, limit, plStorageLimit), plSource+":796")
		}
	}
	return nil
}
