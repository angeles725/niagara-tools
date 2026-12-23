package blackbox

// n4_totalizer_audit (#1223): every numeric and discrete totalizer with its totals and reset time, and whether a
// history that logs one of its totals has a Min or Max rollover specified (a reset or a restored older total then
// reads as a spike). Three BQL at most; a slot the station does not answer is null with a note. Read-only.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	totNumeric  = "control:NumericTotalizerExt"
	totDiscrete = "control:DiscreteTotalizerExt"
	totRollover = "rollover_set_on_totalizer_history"
)

// totRig is a servlet rig: MeterA/Tot (numeric, invalid flags without stale, reset time set) feeds LogA, whose history
// extension has the facets given (the slot names are those of a 4.15.6.20 station, #1223); MeterB/Tot (numeric, stale among the flags, never reset) feeds LogB, whose history
// has no rollover; Run/DiscTot is discrete and has no eaTimeUpdateInterval. rows answers each type's query.
func totRig(t *testing.T, facetsA string, rows map[string]string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	var tots []Component
	for _, meter := range []string{"MeterA", "MeterB"} {
		tot := r.Add(r.Add("3", meter, "control:NumericPoint").Handle, "Tot", totNumeric)
		tots = append(tots, tot)
		flags, reset := "3", "2026-12-01T00:00:00.000-06:00" // baja:Status bits in hex: disabled, fault
		if meter == "MeterB" {
			flags, reset = "13", "null" // disabled, fault, stale
		}
		tsSlot(r, tot, "total", "baja:Double", "1250.5")
		tsSlot(r, tot, "timeOfTotalReset", "baja:AbsTime", reset)
		tsSlot(r, tot, "totalizationInterval", "baja:String", "Hourly")
		tsSlot(r, tot, "invalidValueFlags", "baja:Status", flags)
	}
	for i, facets := range []string{facetsA, "precision=i:1"} {
		logged := r.Add("3", "Log"+string(rune('A'+i)), "control:NumericWritable")
		tsSlot(r, r.Add(logged.Handle, "history", "history:NumericIntervalExt"), "valueFacets", "baja:Facets", facets)
		r.Link(tots[i], "total", logged, "in16")
	}
	disc := r.Add(r.Add("3", "Run", "control:BooleanPoint").Handle, "DiscTot", totDiscrete)
	tsSlot(r, disc, "elapsedActiveTime", "baja:RelTime", "3600000")
	tsSlot(r, disc, "changeOfStateCount", "baja:Long", "12")
	routes := []boxstation.OrdRoute{}
	for typ, body := range rows {
		routes = append(routes, boxstation.OrdRoute{Needle: "from " + typ, Body: []byte(body)})
	}
	routeOrds(sv, routes...)
	return r, sv
}

func totRows() map[string]string {
	return map[string]string{totNumeric: "Slot Path\nslot:/Folder/MeterA/Tot\nslot:/Folder/MeterB/Tot\n", totDiscrete: "Slot Path\nslot:/Folder/Run/DiscTot\n"}
}

func totRun(r *Rig, args Args) map[string]any {
	r.T.Helper()
	return r.Srv.OK("n4_totalizer_audit", args)
}

// totFindings is "<finding> <last path segment of ord>" of each finding, in order.
func totFindings(out map[string]any) []string {
	var got []string
	for _, f := range objects(out["findings"].(map[string]any)["items"]) {
		parts := strings.Split(f["ord"].(string), "/")
		got = append(got, f["finding"].(string)+" "+parts[len(parts)-1]+"@"+parts[len(parts)-2])
	}
	return got
}

func TestTotalizerAuditListsEveryTotalizerWithItsTotalsAndResetTime(t *testing.T) {
	t.Parallel()
	r, _ := totRig(t, "max=d:1000", totRows())
	out := totRun(r, nil)
	num := out["totalizers"].(map[string]any)["numeric"].(map[string]any)
	items := objects(num["items"])
	if num["count"] != 2.0 || len(items) != 2 || items[0]["ord"] != "station:|slot:/Folder/MeterA/Tot" || items[0]["total"] != "1250.5" ||
		items[0]["last_reset"] != "2026-12-01T00:00:00.000-06:00" || items[0]["invalid_flags"] != "disabled,fault" || items[1]["last_reset"] != nil {
		t.Errorf("numeric = %v", num)
	}
	disc := objects(out["totalizers"].(map[string]any)["discrete"].(map[string]any)["items"])[0]
	if totals := disc["totals"].(map[string]any); totals["elapsedActiveTime"] != "3600000" || totals["changeOfStateCount"] != "12" {
		t.Errorf("discrete = %v", disc)
	}
}

func TestTotalizerAuditAHistoryOfATotalWithAMaxRolloverIsAFindingAndAnUnspecifiedOneIsNot(t *testing.T) {
	t.Parallel()
	r, _ := totRig(t, "max=d:1000", totRows())
	out := totRun(r, nil)
	var found []map[string]any
	for _, f := range objects(out["findings"].(map[string]any)["items"]) {
		if f["finding"] == totRollover {
			found = append(found, f)
		}
	}
	if len(found) != 1 || found[0]["ord"] != "station:|slot:/Folder/LogA/history" || found[0]["totalizer"] != "station:|slot:/Folder/MeterA/Tot" {
		t.Fatalf("rollover findings = %v", found)
	}
	for _, want := range []string{"spike", "check", "block 1478 §1478.4"} {
		if text, _ := found[0]["fact"].(string); !strings.Contains(text, want) {
			t.Errorf("fact lacks %q: %v", want, found[0]["fact"])
		}
	}
	r, _ = totRig(t, "precision=i:2", totRows())
	for _, f := range totFindings(totRun(r, nil)) {
		if strings.HasPrefix(f, totRollover) {
			t.Errorf("rollover unspecified gave %s", f)
		}
	}
}

func TestTotalizerAuditSaysStaleIsIntegratedAndNeverResetAsInformation(t *testing.T) {
	t.Parallel()
	r, _ := totRig(t, "precision=i:2", totRows())
	out := totRun(r, nil)
	if got := strings.Join(totFindings(out), "|"); got != "stale_is_integrated Tot@MeterA|never_reset Tot@MeterB" {
		t.Errorf("findings = %s", got)
	}
	items := objects(out["findings"].(map[string]any)["items"])
	if items[0]["severity"] != "check" || items[1]["severity"] != "information" {
		t.Errorf("severity = %v, %v", items[0]["severity"], items[1]["severity"])
	}
}

func TestTotalizerAuditAStationWithNoTotalizerCountsZero(t *testing.T) {
	t.Parallel()
	rows := map[string]string{totNumeric: "Slot Path\n", totDiscrete: "Slot Path\n"}
	r, _ := totRig(t, "max=d:1000", rows)
	out := totRun(r, nil)
	tots := out["totalizers"].(map[string]any)
	if tots["numeric"].(map[string]any)["count"] != 0.0 || tots["discrete"].(map[string]any)["count"] != 0.0 || len(totFindings(out)) != 0 {
		t.Errorf("reply = %v", out)
	}
}

func TestTotalizerAuditAFailedReadIsNotCheckedAndTheOtherKindIsStillAnswered(t *testing.T) {
	t.Parallel()
	rows := totRows()
	delete(rows, totNumeric)
	r, _ := totRig(t, "max=d:1000", rows)
	out := totRun(r, nil)
	tots := out["totalizers"].(map[string]any)
	num := tots["numeric"].(map[string]any)
	if num["status"] != "not_checked" || num["count"] != nil || num["reason"] == nil || tots["discrete"].(map[string]any)["count"] != 1.0 {
		t.Errorf("totalizers = %v", tots)
	}
	if nc := out["not_checked"].([]any); len(nc) != 1 || nc[0] != "numeric" || len(totFindings(out)) != 0 {
		t.Errorf("not_checked = %v findings = %v", out["not_checked"], totFindings(out))
	}
}

func TestTotalizerAuditASlotTheStationDoesNotAnswerIsNullWithANote(t *testing.T) {
	t.Parallel()
	r, _ := totRig(t, "max=d:1000", totRows())
	disc := objects(totRun(r, nil)["totalizers"].(map[string]any)["discrete"].(map[string]any)["items"])[0]
	notes, _ := disc["notes"].([]any)
	if disc["ea_time_update_interval"] != nil || len(notes) == 0 || !strings.Contains(notes[0].(string), "eaTimeUpdateInterval") {
		t.Errorf("discrete = %v", disc)
	}
}

func TestTotalizerAuditAsksAtMostThreeQueriesLimitsTheListAndIsReadOnly(t *testing.T) {
	t.Parallel()
	r, sv := totRig(t, "max=d:1000", totRows())
	out := totRun(r, Args{"limit": 1})
	num := out["totalizers"].(map[string]any)["numeric"].(map[string]any)
	if num["count"] != 2.0 || len(num["items"].([]any)) != 1 || num["more"] != true {
		t.Errorf("numeric = %v", num)
	}
	n := 0
	for _, o := range ordRequests(sv) {
		if strings.Contains(o, "|bql:") {
			n++
		}
	}
	if n > 3 || out["confirmation_token"] != nil || out["plan"] != nil || len(r.Lines("journal.jsonl")) != 0 {
		t.Errorf("%d queries; reply %v", n, out)
	}
}
