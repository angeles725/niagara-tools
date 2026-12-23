package blackbox

// n4_explain_change (#1221): the audit rows, the links into the point, the schedule behind in16 and the
// override now, joined into a verdict that is a lead, never a proof, and never given without a supporting item.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	ecAt     = "2026-12-10T03:10:00.000-06:00" // the window of 1h is 02:10 to 04:10
	ecHeader = "Timestamp,Operation,Target,Slot,Old,New,User\n"
	ecEmpty  = "Slot Path,Out,Override Expiration\n"
)

func ecRow(ts, op, point, slot, value, user string) string {
	return ts + "," + op + ",/Folder/" + point + "," + slot + ",," + value + "," + user + "\n"
}

// ecRig is a servlet rig: each point is linked from Calc or the schedule Occ into in16 and its out text says
// the active level. rows maps a point to the audit rows it answers; noAudit leaves the audit history unanswered.
func ecRig(t *testing.T, rows map[string]string, noAudit bool) (*Rig, *boxstation.Servlets, Component) {
	t.Helper()
	r, sv := servletRig(t, nil)
	occ, calc := r.Add("3", "Occ", "schedule:BooleanSchedule"), r.Add("3", "Calc", "")
	for name, from := range map[string]Component{"UserPt": calc, "LinkPt": calc, "SchedPt": occ, "Lvl8Pt": calc} {
		r.Link(from, "out", r.Add("3", name, "control:NumericWritable"), "in16")
	}
	r.Add("3", "ExpPt", "control:NumericWritable")
	r.Add("3", "QuietPt", "control:NumericWritable")
	drv := r.Add("3", "DrvPt", "control:NumericPoint")
	r.Add(drv.Handle, "proxyExt", "modbusAsync:ModbusAsyncProxyExt")
	numeric := ecEmpty + "slot:/Folder/UserPt,1.0 {ok} @ 16,null\nslot:/Folder/LinkPt,1.0 {ok} @ 16,null\n" +
		"slot:/Folder/SchedPt,1.0 {ok} @ 16,null\nslot:/Folder/Lvl8Pt,1.0 {ok} @ 8,null\n" +
		"slot:/Folder/ExpPt,1.0 {ok} @ 16,null\nslot:/Folder/QuietPt,1.0 {ok} @ 16,null\n"
	routes := []boxstation.OrdRoute{
		{Needle: "select count(*)", Body: []byte("count(toString)\n1\n")},
		{Needle: "schedule:ControlSchedule", Body: []byte("Slot Path,Handle\nslot:/Folder/Occ," + occ.Handle + "\n")},
		{Needle: "control:NumericWritable", Body: []byte(numeric)},
		{Needle: "control:BooleanWritable", Body: []byte(ecEmpty)},
		{Needle: "control:EnumWritable", Body: []byte(ecEmpty)},
		{Needle: "control:StringWritable", Body: []byte(ecEmpty)},
	}
	for point, body := range rows {
		routes = append(routes, boxstation.OrdRoute{Needle: "target like '/Folder/" + point + "'", Body: []byte(ecHeader + body)})
	}
	if !noAudit {
		routes = append(routes, boxstation.OrdRoute{Needle: "AuditHistory", Body: []byte(ecHeader)})
	}
	routeOrds(sv, routes...)
	return r, sv, calc
}

func ecExplain(r *Rig, point string) map[string]any {
	r.T.Helper()
	return r.Srv.OK("n4_explain_change", Args{"point": "station:|slot:/Folder/" + point, "at": ecAt})
}

// ecSupport is the kinds of the support items of a verdict.
func ecSupport(out map[string]any) []string {
	var kinds []string
	for _, k := range field(out["support"], "kind") {
		s, _ := k.(string)
		kinds = append(kinds, s)
	}
	return kinds
}

func ecWant(t *testing.T, out map[string]any, verdict string, support ...string) {
	t.Helper()
	if got := ecSupport(out); out["verdict"] != verdict || strings.Join(got, ",") != strings.Join(support, ",") {
		t.Errorf("verdict %v support %v, want %s %v (reply %v)", out["verdict"], got, verdict, support, out)
	}
}

func TestExplainChangeSaysUserForAnAuditRowInTheWindowAndListsTheLinkAsContext(t *testing.T) {
	t.Parallel()
	r, _, calc := ecRig(t, map[string]string{"UserPt": ecRow("2026-12-10T03:05:00.000-06:00", "Changed", "UserPt", "in16", "5.0", "alice")}, false)
	out := ecExplain(r, "UserPt")
	ecWant(t, out, "user", "audit_row")
	if rows := objects(out["audit_rows"]); len(rows) != 1 || rows[0]["user"] != "alice" {
		t.Errorf("audit_rows = %v", out["audit_rows"])
	}
	links := objects(out["links_in"])
	if len(links) != 1 || links[0]["slot"] != "in16" || links[0]["source_ord"] != "h:"+calc.Handle || links[0]["source_slot"] != "out" {
		t.Errorf("links_in = %v", out["links_in"])
	}
}

func TestExplainChangeSaysLinkForALinkIntoTheInputThatHoldsTheActiveLevel(t *testing.T) {
	t.Parallel()
	r, _, _ := ecRig(t, nil, false)
	out := ecExplain(r, "LinkPt")
	ecWant(t, out, "link", "link")
	if out["schedule"] != nil || out["audit_rows"] == nil || len(objects(out["audit_rows"])) != 0 {
		t.Errorf("schedule %v audit_rows %v", out["schedule"], out["audit_rows"])
	}
}

func TestExplainChangeSaysScheduleWhenThatLinkComesFromASchedule(t *testing.T) {
	t.Parallel()
	r, _, _ := ecRig(t, nil, false)
	out := ecExplain(r, "SchedPt")
	ecWant(t, out, "schedule", "link")
	if out["schedule"] != "station:|slot:/Folder/Occ" {
		t.Errorf("schedule = %v", out["schedule"])
	}
}

func TestExplainChangeAnInputThatIsNotTheActiveLevelIsNoExplanation(t *testing.T) {
	t.Parallel()
	r, _, _ := ecRig(t, nil, false)
	out := ecExplain(r, "Lvl8Pt") // the link is into in16 but the active level is 8
	ecWant(t, out, "unknown")
	if ov, _ := out["override"].(map[string]any); ov["level"] != 8.0 || len(objects(out["links_in"])) != 1 {
		t.Errorf("override %v links_in %v", out["override"], out["links_in"])
	}
}

func TestExplainChangeSaysOverrideExpiryWhenTheAppliedDurationEndsInsideTheWindow(t *testing.T) {
	t.Parallel()
	start := "2026-12-10T02:00:00.000-06:00" // before the window: its 30 minutes end at 02:30, inside it
	r, _, _ := ecRig(t, map[string]string{"ExpPt": ecRow(start, "Invoked", "ExpPt", "override", "30 minutes", "alice")}, false)
	out := ecExplain(r, "ExpPt")
	ecWant(t, out, "override-expiry", "audit_row")
	if rows := objects(out["audit_rows"]); len(rows) != 0 {
		t.Errorf("a row before the window is no audit_row of the window: %v", rows)
	}
}

func TestExplainChangeAnOverrideThatEndsOutsideTheWindowOrNeverIsNoExpiry(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"5 hours", "permanent"} {
		r, _, _ := ecRig(t, map[string]string{"ExpPt": ecRow("2026-12-10T02:00:00.000-06:00", "Invoked", "ExpPt", "override", value, "alice")}, false)
		ecWant(t, ecExplain(r, "ExpPt"), "unknown")
	}
}

func TestExplainChangeSaysDriverForAProxyPointWithNoAuditRowAndNoLink(t *testing.T) {
	t.Parallel()
	r, _, _ := ecRig(t, nil, false)
	ecWant(t, ecExplain(r, "DrvPt"), "driver", "proxy_ext")
}

func TestExplainChangeSaysUnknownWhenNoRuleIsMet(t *testing.T) {
	t.Parallel()
	r, _, _ := ecRig(t, nil, false)
	out := ecExplain(r, "QuietPt")
	ecWant(t, out, "unknown")
}

func TestExplainChangeAFailedAuditReadIsUnknownNotCheckedAndNeverLinkByElimination(t *testing.T) {
	t.Parallel()
	r, _, _ := ecRig(t, nil, true)
	out := ecExplain(r, "LinkPt")
	ecWant(t, out, "unknown")
	rows, _ := out["audit_rows"].(map[string]any)
	if rows["status"] != "not_checked" || rows["reason"] == nil || len(objects(out["links_in"])) != 1 {
		t.Errorf("audit_rows %v links_in %v", out["audit_rows"], out["links_in"])
	}
}

func TestExplainChangeSaysTheConfigurationIsReadNowAndThatItIsALeadNotAProof(t *testing.T) {
	t.Parallel()
	r, _, _ := ecRig(t, nil, false)
	out := ecExplain(r, "LinkPt")
	caveat, _ := out["caveat"].(string)
	for _, want := range []string{"now", "not at the time", "added since", "lead", "not a proof"} {
		if !strings.Contains(caveat, want) {
			t.Errorf("caveat lacks %q: %q", want, caveat)
		}
	}
	if link := objects(out["links_in"])[0]; link["read_now"] != true {
		t.Errorf("link = %v", link)
	}
}

func TestExplainChangeReadsTheAuditOnceAndIsReadOnly(t *testing.T) {
	t.Parallel()
	r, sv, _ := ecRig(t, nil, false)
	out := ecExplain(r, "LinkPt")
	n := 0
	for _, o := range ordRequests(sv) {
		if strings.Contains(o, "AuditHistory") && strings.Contains(o, "target like") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("audit rows asked %d times", n)
	}
	if out["confirmation_token"] != nil || out["plan"] != nil || out["batch_id"] != nil {
		t.Errorf("a read carries a token, a plan or a batch")
	}
	if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
		t.Errorf("journal = %v", lines)
	}
}

func TestExplainChangeRefusesATimeItCannotReadAndAWindowThatIsNotASpan(t *testing.T) {
	t.Parallel()
	r, _, _ := ecRig(t, nil, false)
	for _, args := range []Args{{"point": "station:|slot:/Folder/LinkPt", "at": "yesterday"},
		{"point": "station:|slot:/Folder/LinkPt", "at": ecAt, "window": "soon"},
		{"point": "Folder", "at": ecAt}} {
		if msg := r.Srv.Err("n4_explain_change", args); msg == "" || strings.Contains(msg, "unknown tool") {
			t.Errorf("args %v: %q", args, msg)
		}
	}
}
