package blackbox

// A totalizer extension of a 4.15.6.20 station, read with n4_read_slots on a component made for the purpose (#1223):
// numeric: total, totalFacets, propagateFlags, invalidValueFlags {disabled,fault,down}, timeOfTotalReset,
// totalizationInterval; discrete: changeOfStateTime, timeOfStateCountReset, timeOfActiveTimeReset, changeOfStateCount,
// elapsedActiveTime, eaTimeUpdateInterval 10 seconds. A slot at its default is not in the load, so the reader asks the
// type contract for it; the names the research block guessed (timeOfLastReset, interval, invalidFlags) do not exist.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func totDefaultsContracts() map[string]any {
	prop := func(name string, v map[string]any) map[string]any {
		return map[string]any{"st": "p", "n": name, "v": v}
	}
	total := map[string]any{"nm": "p", "t": "baja:StatusNumeric", "d": "0,0 {ok}", "s": []any{
		map[string]any{"nm": "p", "n": "value", "v": "0.0"}, map[string]any{"nm": "p", "n": "status", "v": "0"}}}
	return map[string]any{
		totNumeric: map[string]any{"p": "baja:Component", "c": []any{prop("total", total),
			prop("invalidValueFlags", map[string]any{"nm": "p", "t": "baja:Status", "v": "7"}),
			prop("timeOfTotalReset", map[string]any{"nm": "p", "t": "baja:AbsTime", "v": "2026-12-13T23:14:00.000-06:00"}),
			prop("totalizationInterval", map[string]any{"nm": "p", "t": "baja:String", "v": "minutely"})}},
		totDiscrete: map[string]any{"p": "baja:Component", "c": []any{
			prop("changeOfStateCount", map[string]any{"nm": "p", "t": "baja:Integer", "v": "0"}),
			prop("elapsedActiveTime", map[string]any{"nm": "p", "t": "baja:RelTime", "v": "0"}),
			prop("eaTimeUpdateInterval", map[string]any{"nm": "p", "t": "baja:RelTime", "v": "10000"}),
			prop("timeOfStateCountReset", map[string]any{"nm": "p", "t": "baja:AbsTime", "v": "2026-12-13T23:21:00.000-06:00"}),
			prop("timeOfActiveTimeReset", map[string]any{"nm": "p", "t": "baja:AbsTime", "v": "2026-12-13T23:22:00.000-06:00"})}},
		"baja:Component": map[string]any{}}
}

func totDefaultsRig(t *testing.T) *Rig {
	t.Helper()
	r, sv := servletRig(t, nil)
	r.Station.SetRegistry(totDefaultsContracts())
	r.Add(r.Add("3", "Meter", "control:NumericWritable").Handle, "tot", totNumeric)
	r.Add(r.Add("3", "Run", "control:BooleanWritable").Handle, "dtot", totDiscrete)
	routeOrds(sv, boxstation.OrdRoute{Needle: "from " + totNumeric, Body: []byte("Slot Path\nslot:/Folder/Meter/tot\n")},
		boxstation.OrdRoute{Needle: "from " + totDiscrete, Body: []byte("Slot Path\nslot:/Folder/Run/dtot\n")})
	return r
}

func TestTotalizerAuditReadsTheSlotsAStationHasAndTheDefaultsItsLoadLeavesOut(t *testing.T) {
	t.Parallel()
	out := totRun(totDefaultsRig(t), nil)
	tots := out["totalizers"].(map[string]any)
	num := objects(tots["numeric"].(map[string]any)["items"])[0]
	if num["last_reset"] != "2026-12-13T23:14:00.000-06:00" || num["interval"] != "minutely" || num["invalid_flags"] != "disabled,fault,down" ||
		num["total"] != "0.0" || len(num["notes"].([]any)) != 0 {
		t.Errorf("numeric = %v", num)
	}
	disc := objects(tots["discrete"].(map[string]any)["items"])[0]
	wantTotals := map[string]any{"elapsedActiveTime": "0", "changeOfStateCount": "0"}
	if disc["ea_time_update_interval"] != "10000" || !reflect.DeepEqual(disc["totals"], wantTotals) ||
		disc["state_count_reset"] != "2026-12-13T23:21:00.000-06:00" || disc["active_time_reset"] != "2026-12-13T23:22:00.000-06:00" ||
		len(disc["notes"].([]any)) != 0 {
		t.Errorf("discrete = %v", disc)
	}
}

func TestTotalizerAuditSaysStaleIsIntegratedForTheDefaultInvalidFlags(t *testing.T) {
	t.Parallel()
	got := strings.Join(totFindings(totRun(totDefaultsRig(t), nil)), "|")
	if got != "stale_is_integrated tot@Meter" {
		t.Errorf("findings = %s", got)
	}
}
