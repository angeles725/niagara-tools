package readtools_test

// n4_audit_trail_health (#1192): the configuration of AuditHistoryService and its
// SecurityAuditHistorySource and what their histories hold, from a fake station. Read-only: BQL
// reads of the two sources and of the two histories, nothing else.

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

var trailZone = time.FixedZone("", -6*3600)

// trailTime is the encodeToString text of the time day d (of 2026-11) at hour h.
func trailTime(day, hour int) string {
	return time.Date(2026, 11, day, hour, 0, 0, 0, trailZone).Format("2006-01-02T15:04:05.000-07:00")
}

// trailRec is one history record: time, operation, user, slot name, target.
type trailRec struct{ at, op, user, slot, target string }

// trailHist is what one history answers: its count and records (newest first, as asked), or a
// failure code for the count.
type trailHist struct {
	records []trailRec
	count   int // answered count; 0 means len(records)
	fail    int // HTTP status of the count read
}

// trailSource is one source's config row ("" for no component): enabled, capacity, policy, last.
func trailSource(path, enabled, capacity, policy string) string {
	if path == "" {
		return ""
	}
	return path + "," + enabled + "," + capacity + "," + policy + "," + trailTime(12, 8) + "\n"
}

// trailRig connects a station answering the two source reads and the two histories.
func trailRig(t *testing.T, service, security string, audit, sec trailHist) *readtoolstest.Server {
	t.Helper()
	fixedNow(t, "2026-11-13T18:00:00Z")
	st := readtoolstest.NewStation()
	st.NoAbout = true
	s := readtoolstest.NewServer(st, session.Config{})
	head := "Slot Path,Enabled,Encode To String,Encode To String,Encode To String\n"
	routes := []readtoolstest.OrdRoute{
		{Needle: "from history:AuditHistoryService", Body: head + service},
		{Needle: "from history:SecurityAuditHistorySource", Body: head + security}}
	for _, h := range []struct {
		id   string
		data trailHist
	}{{"AuditHistory", audit}, {"SecurityHistory", sec}} {
		n := h.data.count
		if n == 0 {
			n = len(h.data.records)
		}
		body := "Encode To String,Operation,User Name,Slot Name,Target\n"
		for _, r := range h.data.records {
			body += strings.Join([]string{r.at, csvCell(r.op), r.user, r.slot, r.target}, ",") + "\n"
		}
		routes = append(routes, readtoolstest.OrdRoute{Needle: h.id + "|bql:select count(*)", Body: fmt.Sprintf("count(toString)\n%d\n", n), Code: h.data.fail},
			readtoolstest.OrdRoute{Needle: h.id + "|bql:select timestamp", Body: body})
	}
	st.OrdRoutes = routes
	s.Connect(t)
	return s
}

// csvCell quotes a cell holding a comma.
func csvCell(s string) string {
	if strings.Contains(s, ",") {
		return `"` + s + `"`
	}
	return s
}

const (
	svcPath = "slot:/Services/AuditHistoryService"
	secPath = "slot:/Services/AuditHistoryService/SecurityAuditHistorySource"
)

// quiet is a history of n records an hour apart, newest first, each by user "admin".
func quiet(n int) trailHist {
	var recs []trailRec
	for i := 0; i < n; i++ {
		recs = append(recs, trailRec{at: time.Date(2026, 11, 12, 8, 0, 0, 0, trailZone).Add(-time.Duration(i) * time.Hour).Format("2006-01-02T15:04:05.000-07:00"),
			op: "Changed", user: "admin", slot: "x", target: "slot:/A"})
	}
	return trailHist{records: recs}
}

func trailFinding(out *pyjson.Object, source, finding string) *pyjson.Object {
	for _, f := range field(out, "findings").([]any) {
		o := f.(*pyjson.Object)
		if field(o, "source") == source && field(o, "finding") == finding {
			return o
		}
	}
	return nil
}

func TestAuditTrailHealthReportsAnAbsentService(t *testing.T) {
	s := trailRig(t, "", "", trailHist{}, trailHist{})
	out := callOK(t, s, "n4_audit_trail_health")
	if trailFinding(out, "AuditHistoryService", "service_absent") == nil {
		t.Errorf("findings %s", pyjson.Repr(field(out, "findings")))
	}
	for _, o := range sent(s) {
		if strings.Contains(o, "history:/") {
			t.Errorf("a history was read although the service is absent: %s", o)
		}
	}
}

func TestAuditTrailHealthFlagsADisabledSource(t *testing.T) {
	out := callOK(t, trailRig(t, trailSource(svcPath, "false", "1:5000", "roll"), trailSource(secPath, "true", "1:5000", "roll"), quiet(3), quiet(3)), "n4_audit_trail_health")
	if trailFinding(out, "AuditHistoryService", "source_disabled") == nil || trailFinding(out, "SecurityAuditHistorySource", "source_disabled") != nil {
		t.Errorf("findings %s", pyjson.Repr(field(out, "findings")))
	}
	out = callOK(t, trailRig(t, trailSource(svcPath, "true", "1:5000", "roll"), trailSource(secPath, "false", "1:5000", "roll"), quiet(3), quiet(3)), "n4_audit_trail_health")
	if trailFinding(out, "SecurityAuditHistorySource", "source_disabled") == nil || trailFinding(out, "AuditHistoryService", "source_disabled") != nil {
		t.Errorf("findings %s", pyjson.Repr(field(out, "findings")))
	}
}

func TestAuditTrailHealthComputesTheWindowOfAFullDefaultHistory(t *testing.T) {
	out := callOK(t, trailRig(t, trailSource(svcPath, "true", "1:500", "roll"), trailSource(secPath, "true", "1:500", "roll"), quiet(500), quiet(10)), "n4_audit_trail_health")
	if f := trailFinding(out, "AuditHistoryService", "default_capacity"); f == nil {
		t.Errorf("findings %s", pyjson.Repr(field(out, "findings")))
	}
	w := trailFinding(out, "AuditHistoryService", "window")
	if w == nil || field(w, "window") != "20d19h" || field(w, "oldest") == nil || field(w, "newest") != trailTime(12, 8) {
		t.Fatalf("window finding %s", pyjson.Repr(w))
	}
	if trailFinding(out, "SecurityAuditHistorySource", "window") != nil {
		t.Errorf("a history that is not full has no window: %s", pyjson.Repr(field(out, "findings")))
	}
}

func TestAuditTrailHealthHasNoDefaultFindingAtAnotherCapacity(t *testing.T) {
	out := callOK(t, trailRig(t, trailSource(svcPath, "true", "1:5000", "roll"), trailSource(secPath, "true", "1:500", "stop"), quiet(500), quiet(10)), "n4_audit_trail_health")
	if trailFinding(out, "AuditHistoryService", "default_capacity") != nil || trailFinding(out, "SecurityAuditHistorySource", "default_capacity") != nil {
		t.Errorf("findings %s", pyjson.Repr(field(out, "findings")))
	}
}

func TestAuditTrailHealthDoesNotJudgeCompliance(t *testing.T) {
	out := callOK(t, trailRig(t, trailSource(svcPath, "true", "1:500", "roll"), trailSource(secPath, "true", "1:500", "roll"), quiet(500), quiet(5)), "n4_audit_trail_health")
	if text := strings.ToLower(pyjson.Repr(out)); strings.Contains(text, "compliant") || strings.Contains(text, "compliance") {
		t.Errorf("the reply judges: %s", text)
	}
}

func TestAuditTrailHealthRefusesABadGapThresholdBeforeAnyRead(t *testing.T) {
	s := trailRig(t, "", "", trailHist{}, trailHist{})
	if text := callFail(t, s, "n4_audit_trail_health", "gap_threshold", "soon"); !strings.Contains(text, "gap_threshold must be a span") || len(sent(s)) != 0 {
		t.Errorf("%s, sent %q", text, sent(s))
	}
}
