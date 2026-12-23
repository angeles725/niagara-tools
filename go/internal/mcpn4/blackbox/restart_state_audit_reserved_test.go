package blackbox

// `in` is a word of BQL: a 4.15.6.20 station answers `select slotPath, in from kitControl:OneShot` with HTTP 400 and
// the same select with the name quoted ("in") with its rows (#1222). So the one-shot class was not_checked on a real
// station whatever it held. The fake station cannot refuse a query, so the test reads the query that was sent.

import (
	"strings"
	"testing"
)

func rsaQueryFor(t *testing.T, requests []string, typ string) string {
	t.Helper()
	for _, req := range requests {
		if strings.Contains(req, "from "+typ) {
			return req
		}
	}
	t.Fatalf("no query for %s in %d requests", typ, len(requests))
	return ""
}

func TestRestartStateAuditQuotesTheInputNameThatIsAWordOfBQL(t *testing.T) {
	t.Parallel()
	r, sv := rsaRig(t, rsaRows())
	out := rsaRun(r, nil)
	got := rsaQueryFor(t, ordRequests(sv), rsaShot)
	if !strings.Contains(got, `select slotPath, "in" from `+rsaShot) {
		t.Errorf("one-shot query = %q", got)
	}
	shot, _ := out["classes"].(map[string]any)["one_shot"].(map[string]any)
	if shot["status"] != "ok" || shot["count"] != 2.0 || shot["unjudged"] != 0.0 {
		t.Errorf("one_shot = %v", shot)
	}
	if !strings.Contains(strings.Join(rsaFindings(out), "|"), "a Shot") {
		t.Errorf("findings = %v", rsaFindings(out))
	}
}

func TestRestartStateAuditLeavesTheOtherQueriesAsTheyWere(t *testing.T) {
	t.Parallel()
	r, sv := rsaRig(t, rsaRows())
	rsaRun(r, nil)
	for typ, want := range map[string]string{rsaCounter: "select slotPath, countUp, countDown from ",
		rsaLatch: "select slotPath, clock from ", rsaWr: "select slotPath, minInactiveTime, setMinInactiveTimeOnStart from "} {
		if got := rsaQueryFor(t, ordRequests(sv), typ); !strings.Contains(got, want+typ) {
			t.Errorf("%s query = %q, want %q", typ, got, want+typ)
		}
	}
}

// A kitControl:LeadLagRuntime of a 4.15.6.20 station has the outputs outA to outJ and one input feedback (read with
// n4_read_slots on a component made for the purpose), not out<N> and feedback<N> (#1222).
func TestRestartStateAuditCheckDReadsTheLetteredOutputsAndTheSingleFeedbackInput(t *testing.T) {
	t.Parallel()
	rows := rsaRows()
	rows[rsaLead] += "slot:/Folder/LL3\nslot:/Folder/LL4\n"
	r, _ := rsaRig(t, rows)
	ll3, ll4, act, calc := r.Add("3", "LL3", rsaLead), r.Add("3", "LL4", rsaLead), r.Add("3", "Act2", "test:Handler"), r.Add("3", "Calc2", "")
	r.Link(ll3, "outA", act, "fire")
	r.Link(ll4, "outB", act, "fire")
	r.Link(calc, "out", ll4, "feedback")
	got := strings.Join(rsaFindings(rsaRun(r, nil)), "|")
	if !strings.Contains(got, "d LL1") || !strings.Contains(got, "d LL3") || strings.Contains(got, "d LL4") || strings.Contains(got, "d LL2") {
		t.Errorf("findings = %s", got)
	}
}
