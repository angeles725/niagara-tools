package readtools_test

// n4_histories_audit when the station refuses the changeTolerance column (#1191): the original
// 9-column extension select is rerun once, storage.cov_zero_tolerance is null with a note, and
// every other field of the audit is the one the 10-column read gives.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
)

// fallbackRows are a recording numeric history, a disabled one and a numeric COV one.
func fallbackRows() []string {
	rows := []string{stExt("a", "NumericIntervalHistoryExt", "/F/a", "1:500", "false:900000", "-"),
		stExt("off", "NumericIntervalHistoryExt", "/F/off", "1:500", "false:900000", "-"),
		stExt("c", "NumericCovHistoryExt", "/F/c", "1:341", "true:0", "0.0")}
	rows[1] = strings.Replace(rows[1], ",true,", ",false,", 1)
	return rows
}

// refusingRig is storageRig whose select with the tolerance, status and faultCause columns answers HTTP 400 and whose 9-column one answers.
func refusingRig(t *testing.T) *readtoolstest.Server {
	t.Helper()
	s := storageRig(t, false, "JACE-8000", fallbackRows()...)
	// the rows hold a 10th cell: the 9-column answer must not
	for i, r := range s.Station.OrdRoutes {
		if r.Needle == "history:HistoryExt" {
			body := r.Body
			lines := strings.Split(strings.TrimSpace(body), "\n")
			for j := 1; j < len(lines); j++ {
				if k := strings.LastIndex(lines[j], ","); strings.Count(lines[j], ",") == 9 {
					lines[j] = lines[j][:k]
				}
			}
			s.Station.OrdRoutes[i].Body = strings.Join(lines, "\n") + "\n"
		}
	}
	s.Station.OrdRoutes = append([]readtoolstest.OrdRoute{{Needle: "faultCause from history:HistoryExt", Code: 400}}, s.Station.OrdRoutes...)
	return s
}

func TestHistoriesAuditRerunsTheNineColumnSelectWhenTheStationRefusesTheToleranceColumn(t *testing.T) {
	s := refusingRig(t)
	out := auditReply(t, s)
	var exts []string
	for _, o := range sent(s) {
		if strings.Contains(o, "from history:HistoryExt") {
			exts = append(exts, o)
		}
	}
	if len(exts) != 2 || !strings.Contains(exts[0], "changeTolerance") || strings.Contains(exts[1], "changeTolerance") ||
		!strings.Contains(exts[1], "historyName.encodeToString from history:HistoryExt") {
		t.Fatalf("extension selects sent: %q", exts)
	}
	base := auditReply(t, storageRig(t, true, "JACE-8000", fallbackRows()...))
	if out.Len() == 0 || field(out, "requests") != field(base, "requests").(int)+1 {
		t.Errorf("requests %v, want the 10-column audit's %v plus the retry", field(out, "requests"), field(base, "requests"))
	}
	for _, k := range []string{"no_history", "disabled", "stale", "near_capacity", "colliding_ids", "pending_rename", "counts", "truncated"} {
		if got, want := pyjson.Repr(field(out, k)), pyjson.Repr(field(base, k)); got != want {
			t.Errorf("%s\n got %s\nwant %s", k, got, want)
		}
	}
	if got := pyjson.Repr(field(out, "disabled")); !strings.Contains(got, "/F/off") {
		t.Errorf("disabled %s", got)
	}
}

func TestHistoriesAuditToleranceIsNullWithARefusedNoteAfterTheRetry(t *testing.T) {
	st := storageOf(t, auditReply(t, refusingRig(t)))
	if v, ok := st.Get("cov_zero_tolerance"); !ok || v != nil {
		t.Errorf("cov_zero_tolerance %v", v)
	}
	if note, _ := field(st, "cov_zero_tolerance_note").(string); !strings.Contains(note, "refused the changeTolerance column") {
		t.Errorf("note %q", note)
	}
	if field(st, "estimated_bytes") != 9856+9856 || field(st, "estimated_histories") != 2 {
		t.Errorf("the estimate needs no tolerance: %s", pyjson.Repr(st))
	}
}

func TestHistoriesAuditFailsWhenBothExtensionSelectsFail(t *testing.T) {
	s := refusingRig(t)
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{{Needle: "from history:HistoryExt", Code: 400}}
	text := callFail(t, s, "n4_histories_audit")
	if !strings.Contains(text, "the history extensions could not be read") || len(sent(s)) != 2 {
		t.Errorf("%s, sent %q", text, sent(s))
	}
}

func TestHistoriesAuditStorageNotesThatRequestsExcludesTheHostLoad(t *testing.T) {
	st := storageOf(t, auditReply(t, storageRig(t, true, "JACE-8000", fallbackRows()...)))
	if got := pyjson.Repr(field(st, "notes")); !strings.Contains(got, "requests does not count the SystemService load") {
		t.Errorf("notes %s", got)
	}
}
