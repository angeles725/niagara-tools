package blackbox

// n4_restart_state_audit (#1222): the stock kitControl and control objects that act differently after a station
// restart, counted per type with their restart class, and four findings: an edge object whose input is true now and
// whose output feeds an action, a writable input or another counter (a); a latch whose out feeds an alarm extension or
// a command (b); a BooleanWritable with a minimum off time that is not applied at start (c); a lead-lag output in use
// with its feedback input unlinked (d). Read-only; nothing is called a fault.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	rsaCounter = "kitControl:Counter"
	rsaShot    = "kitControl:OneShot"
	rsaLatch   = "kitControl:BooleanLatch"
	rsaLatchB  = "kitControl:Latch"
	rsaLead    = "kitControl:LeadLagRuntime"
	rsaSeq     = "kitControl:Sequence"
	rsaWr      = "control:BooleanWritable"
)

// rsaRows is the answer of each type's query: counters (countUp, countDown), one-shots (in), latches (clock),
// lead-lags and sequences (the path only), boolean writables (minInactiveTime, setMinInactiveTimeOnStart).
func rsaRows() map[string]string {
	return map[string]string{
		rsaCounter: "Slot Path,Count Up,Count Down\nslot:/Folder/CntA,true {ok},false {ok}\nslot:/Folder/CntB,true {ok},false {ok}\n" +
			"slot:/Folder/CntC,false {ok},false {ok}\nslot:/Folder/CntD,false {ok},true {ok}\n",
		rsaShot:   "Slot Path,In\nslot:/Folder/Shot,true {ok}\nslot:/Folder/ShotOff,false {ok}\n",
		rsaLatch:  "Slot Path,Clock\nslot:/Folder/LtA,true {ok}\nslot:/Folder/LtB,false {ok}\nslot:/Folder/LtC,false {ok}\n",
		rsaLatchB: "Slot Path,Clock\n",
		rsaLead:   "Slot Path\nslot:/Folder/LL1\nslot:/Folder/LL2\n",
		rsaSeq:    "Slot Path\nslot:/Folder/Seq\n",
		rsaWr: "Slot Path,Min Inactive,On Start\nslot:/Folder/Wr1,30 seconds,false\nslot:/Folder/Wr2,0 seconds,false\n" +
			"slot:/Folder/Wr3,30 seconds,true\nslot:/Folder/Wr4,soon,false\n",
	}
}

// rsaRig is a servlet rig with the objects of rsaRows and these links: CntA out into the action fire of Act, CntB out
// into nothing, CntD out into the counter CntC, Shot out into Wr1 in1, LtA out into the counter CntB, LtB out into the
// alarm extension Alarm, LL1 out2 into Act and its feedback2 unlinked, LL2 out1 into Act with its feedback1 linked.
func rsaRig(t *testing.T, rows map[string]string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	c := map[string]Component{}
	for name, typ := range map[string]string{"CntA": rsaCounter, "CntB": rsaCounter, "CntC": rsaCounter, "CntD": rsaCounter, "Shot": rsaShot,
		"ShotOff": rsaShot, "LtA": rsaLatch, "LtB": rsaLatch, "LtC": rsaLatch, "LL1": rsaLead, "LL2": rsaLead, "Seq": rsaSeq,
		"Wr1": rsaWr, "Wr2": rsaWr, "Wr3": rsaWr, "Wr4": rsaWr, "Act": "test:Handler", "Alarm": "alarm:BooleanChangeOfStateAlarmExt", "Calc": ""} {
		c[name] = r.Add("3", name, typ)
	}
	r.Link(c["CntA"], "out", c["Act"], "fire")
	r.Link(c["CntD"], "out", c["CntC"], "countUp")
	r.Link(c["Shot"], "out", c["Wr1"], "in1")
	r.Link(c["LtA"], "out", c["CntB"], "countUp")
	r.Link(c["LtB"], "out", c["Alarm"], "sourceInput")
	r.Link(c["LL1"], "out2", c["Act"], "fire")
	r.Link(c["LL2"], "out1", c["Act"], "fire")
	r.Link(c["Calc"], "out", c["LL2"], "feedback1")
	r.Station.SetRegistry(map[string]any{"test:Handler": map[string]any{"c": []any{map[string]any{"st": "a", "n": "fire"}}}})
	routes := []boxstation.OrdRoute{}
	for typ, body := range rows {
		routes = append(routes, boxstation.OrdRoute{Needle: "from " + typ, Body: []byte(body)})
	}
	routeOrds(sv, routes...)
	return r, sv
}

func rsaRun(r *Rig, args Args) map[string]any {
	r.T.Helper()
	return r.Srv.OK("n4_restart_state_audit", args)
}

// rsaFindings is "<check> <name>" of each finding, in order.
func rsaFindings(out map[string]any) []string {
	var got []string
	for _, f := range objects(out["findings"].(map[string]any)["items"]) {
		path, _ := f["path"].(string)
		got = append(got, f["check"].(string)+" "+path[strings.LastIndex(path, "/")+1:])
	}
	return got
}

func TestRestartStateAuditFindsEachOfTheFourChecksAndNothingElse(t *testing.T) {
	t.Parallel()
	r, _ := rsaRig(t, rsaRows())
	out := rsaRun(r, nil)
	want := "a CntA|a CntD|a LtA|a Shot|b LtB|c Wr1|d LL1"
	if got := strings.Join(rsaFindings(out), "|"); got != want {
		t.Errorf("findings = %s, want %s", got, want)
	}
	for _, f := range objects(out["findings"].(map[string]any)["items"]) {
		fact, _ := f["fact"].(string)
		if f["type"] == nil || !strings.Contains(fact, "restart") || !strings.Contains(fact, "block 14") || strings.Contains(strings.ToLower(fact), "fault") {
			t.Errorf("finding = %v", f)
		}
	}
	if out["summary"] != "7 object(s) to review before a restart" {
		t.Errorf("summary = %v", out["summary"])
	}
}

func TestRestartStateAuditCountsTheStatefulObjectsPerTypeWithTheirRestartClass(t *testing.T) {
	t.Parallel()
	r, _ := rsaRig(t, rsaRows())
	classes := rsaRun(r, nil)["classes"].(map[string]any)
	for name, count := range map[string]float64{"counter": 4, "one_shot": 2, "latch": 3, "lead_lag": 2, "sequence": 1, "boolean_writable": 4} {
		c, _ := classes[name].(map[string]any)
		if c["count"] != count || c["restart"] == nil || c["status"] != "ok" {
			t.Errorf("%s = %v, want count %v", name, c, count)
		}
	}
}

func TestRestartStateAuditAStationWithNoneOfTheTypesCountsZeroAndFindsNothing(t *testing.T) {
	t.Parallel()
	rows := map[string]string{}
	for typ := range rsaRows() {
		rows[typ] = "Slot Path,A,B\n"
	}
	r, _ := rsaRig(t, rows)
	out := rsaRun(r, nil)
	for name, c := range out["classes"].(map[string]any) {
		if c.(map[string]any)["count"] != 0.0 {
			t.Errorf("%s = %v", name, c)
		}
	}
	if out["summary"] != "0 object(s) to review before a restart" || len(rsaFindings(out)) != 0 {
		t.Errorf("summary %v findings %v", out["summary"], out["findings"])
	}
}

func TestRestartStateAuditAFailedReadIsNotCheckedAndTheOtherClassesAreStillAnswered(t *testing.T) {
	t.Parallel()
	rows := rsaRows()
	delete(rows, rsaShot)
	r, _ := rsaRig(t, rows)
	out := rsaRun(r, nil)
	shot := out["classes"].(map[string]any)["one_shot"].(map[string]any)
	if shot["status"] != "not_checked" || shot["count"] != nil || shot["reason"] == nil {
		t.Errorf("one_shot = %v", shot)
	}
	if got := strings.Join(rsaFindings(out), "|"); got != "a CntA|a CntD|a LtA|b LtB|c Wr1|d LL1" {
		t.Errorf("findings = %s", got)
	}
	if nc := out["not_checked"].([]any); len(nc) != 1 || nc[0] != "one_shot" {
		t.Errorf("not_checked = %v", nc)
	}
}

func TestRestartStateAuditAnUnreadableMinimumOffTimeIsNotAFindingAndIsCounted(t *testing.T) {
	t.Parallel()
	r, _ := rsaRig(t, rsaRows())
	wr := rsaRun(r, nil)["classes"].(map[string]any)["boolean_writable"].(map[string]any)
	if wr["unjudged"] != 1.0 {
		t.Errorf("boolean_writable = %v", wr)
	}
}

func TestRestartStateAuditLimitCutsTheFindingsAndSaysThereIsMoreAndIsReadOnly(t *testing.T) {
	t.Parallel()
	r, sv := rsaRig(t, rsaRows())
	out := rsaRun(r, Args{"limit": 2})
	f := out["findings"].(map[string]any)
	if f["count"] != 7.0 || len(f["items"].([]any)) != 2 || f["more"] != true {
		t.Errorf("findings = %v", f)
	}
	asked := strings.Join(ordRequests(sv), "\n")
	for _, typ := range []string{rsaCounter, rsaShot, rsaLatch, rsaLatchB, rsaLead, rsaSeq, rsaWr} {
		if n := strings.Count(asked, "from "+typ); n != 1 {
			t.Errorf("%s asked %d times", typ, n)
		}
	}
	if out["confirmation_token"] != nil || out["plan"] != nil || len(r.Lines("journal.jsonl")) != 0 {
		t.Errorf("a read carries a token, a plan or a journal line")
	}
}
