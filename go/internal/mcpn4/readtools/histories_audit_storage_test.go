package readtools_test

// n4_histories_audit storage head-room (#1191): a flash estimate of the record-capped numeric
// histories by the vendor formula (computed, never measured), the numeric COV histories with
// tolerance 0, the interval histories faster than min_interval and, on a JACE-9000, the total
// against the vendor's recommended limit. All from the one extension read (one more column) and
// one slot load of the SystemService.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

const systemOrd = "station:|slot:/Services/PlatformServices/SystemService"

// stExt is one extension row: path, type, enabled, id, capacity, interval, tolerance ("-" leaves
// the column out of the row, as a station without it would).
func stExt(name, typ, id, capacity, interval, tolerance string) string {
	cells := []string{"slot:/P/" + name + "/hist", "history:" + typ, "true", id, capacity, "roll", interval, "null", name}
	if tolerance != "-" {
		cells = append(cells, tolerance)
	}
	return strings.Join(cells, ",")
}

// storageRig serves the rows (every history never recorded: no count reads) and a SystemService
// whose model is model ("" leaves the slot out).
func storageRig(t *testing.T, withTolerance bool, model string, rows ...string) *readtoolstest.Server {
	t.Helper()
	st := readtoolstest.NewStation()
	st.NoAbout = true
	s := readtoolstest.NewServer(st, session.Config{})
	header := "Slot Path,Type,Enabled,Id,Encode To String,Encode To String,Encode To String,Encode To String,Encode To String"
	if withTolerance {
		header += ",Encode To String"
		for i, r := range rows {
			if strings.Count(r, ",") == 8 { // a row left without the tolerance cell: empty
				rows[i] = r + ","
			}
		}
	}
	st.OrdRoutes = []readtoolstest.OrdRoute{
		{Needle: "control:ControlPoint", Body: "Slot Path\n"},
		{Needle: "history:HistoryExt", Body: header + "\n" + strings.Join(rows, "\n") + "\n"}}
	sys := [][]any{{"", "h", "s1"}}
	if model != "" {
		sys = append(sys, []any{"model", "t", "baja:String", "v", model})
	}
	st.Trees = map[string]*pyjson.Object{systemOrd: nodes(sys...)}
	s.Connect(t)
	return s
}

func sub(o *pyjson.Object, keys ...string) any {
	var v any = o
	for _, k := range keys {
		obj, ok := v.(*pyjson.Object)
		if !ok {
			return nil
		}
		v, _ = obj.Get(k)
	}
	return v
}

// storageOf is the reply's storage object; a reply without it fails the test.
func storageOf(t *testing.T, out *pyjson.Object) *pyjson.Object {
	t.Helper()
	o, ok := sub(out, "storage").(*pyjson.Object)
	if !ok {
		t.Fatalf("the reply has no storage object: %s", pyjson.Repr(out))
	}
	return o
}

func TestHistoriesAuditStorageEstimateFollowsTheFormula(t *testing.T) {
	s := storageRig(t, true, "", stExt("a", "NumericIntervalHistoryExt", "/F/a", "1:500", "false:900000", "-"),
		stExt("b", "NumericIntervalHistoryExt", "/F/b", "1:340", "false:900000", "-"),
		stExt("c", "NumericIntervalHistoryExt", "/F/c", "1:341", "false:900000", "-"),
		stExt("d", "NumericCovHistoryExt", "/F/d", "1:8640", "true:0", "0.5"))
	out := auditReply(t, s)
	if got := pyjson.Repr(sub(out, "storage", "histories")); got != "[{'history_id': '/F/d', 'ext': 'slot:/P/d/hist', 'capacity': 8640, 'estimated_bytes': 108160}, "+
		"{'history_id': '/F/a', 'ext': 'slot:/P/a/hist', 'capacity': 500, 'estimated_bytes': 9856}, "+
		"{'history_id': '/F/c', 'ext': 'slot:/P/c/hist', 'capacity': 341, 'estimated_bytes': 9856}, "+
		"{'history_id': '/F/b', 'ext': 'slot:/P/b/hist', 'capacity': 340, 'estimated_bytes': 5760}]" {
		t.Errorf("histories %s", got)
	}
	if sub(out, "storage", "estimated_bytes") != 133632 || sub(out, "storage", "estimated_histories") != 4 ||
		sub(out, "storage", "not_estimated") != 0 {
		t.Errorf("storage %s", pyjson.Repr(sub(out, "storage")))
	}
}

func TestHistoriesAuditStorageNeverCallsTheEstimateAMeasurement(t *testing.T) {
	s := storageRig(t, true, "", stExt("a", "NumericIntervalHistoryExt", "/F/a", "1:500", "false:900000", "-"))
	storage := storageOf(t, auditReply(t, s))
	if got := sub(storage, "basis"); got != "computed from each history's configured capacity by the formula, not measured: "+
		"the real size of the history files and the free flash are not read" {
		t.Errorf("basis %v", got)
	}
	if got := sub(storage, "formula"); got != "numeric records only: bytes per history = 1664 + ceil(capacity / 340) x 4096" {
		t.Errorf("formula %v", got)
	}
	for _, k := range storage.Keys() {
		if strings.Contains(k, "measured") || strings.Contains(k, "size_on_disk") {
			t.Errorf("key %q reads as a measurement", k)
		}
	}
}

func TestHistoriesAuditStorageLeavesOutUnlimitedByteCappedAndNonNumericHistories(t *testing.T) {
	s := storageRig(t, true, "", stExt("a", "NumericIntervalHistoryExt", "/F/a", "1:500", "false:900000", "-"),
		stExt("u", "NumericIntervalHistoryExt", "/F/u", "0:0", "false:900000", "-"),
		stExt("m", "NumericIntervalHistoryExt", "/F/m", "2:1048576", "false:900000", "-"),
		stExt("x", "NumericIntervalHistoryExt", "/F/x", "1000 records", "false:900000", "-"),
		stExt("z", "NumericIntervalHistoryExt", "/F/z", "1:0", "false:900000", "-"),
		stExt("n", "BooleanIntervalHistoryExt", "/F/n", "1:500", "false:900000", "-"))
	out := auditReply(t, s)
	if sub(out, "storage", "estimated_bytes") != 9856 || sub(out, "storage", "estimated_histories") != 1 ||
		sub(out, "storage", "not_estimated") != 4 || sub(out, "storage", "not_numeric") != 1 {
		t.Errorf("storage %s", pyjson.Repr(sub(out, "storage")))
	}
}

func TestHistoriesAuditStorageCountsAnIdRecordedByTwoExtensionsOnce(t *testing.T) {
	s := storageRig(t, true, "", stExt("a", "NumericIntervalHistoryExt", "/F/a", "1:500", "false:900000", "-"),
		stExt("b", "NumericIntervalHistoryExt", "/F/a", "1:500", "false:900000", "-"))
	if got := sub(auditReply(t, s), "storage", "estimated_bytes"); got != 9856 {
		t.Errorf("estimated_bytes %v", got)
	}
}

func TestHistoriesAuditListsNumericCovHistoriesWithToleranceZero(t *testing.T) {
	s := storageRig(t, true, "", stExt("z", "NumericCovHistoryExt", "/F/z", "1:500", "true:0", "0.0"),
		stExt("t", "NumericCovHistoryExt", "/F/t", "1:500", "true:0", "0.5"),
		stExt("b", "BooleanCovHistoryExt", "/F/b", "1:500", "true:0", ""),
		stExt("i", "NumericIntervalHistoryExt", "/F/i", "1:500", "false:900000", ""),
		stExt("q", "NumericCovHistoryExt", "/F/q", "1:500", "true:0", ""))
	out := auditReply(t, s)
	if got := pyjson.Repr(sub(out, "storage", "cov_zero_tolerance")); got != "[{'history_id': '/F/z', 'ext': 'slot:/P/z/hist', 'change_tolerance': 0.0}]" {
		t.Errorf("cov_zero_tolerance %s", got)
	}
	if got := sub(out, "storage", "counts", "tolerance_not_answered"); got != 1 {
		t.Errorf("tolerance_not_answered %v", got)
	}
}

func TestHistoriesAuditToleranceIsNullWithANoteWhenTheStationSendsNoColumn(t *testing.T) {
	s := storageRig(t, false, "", stExt("z", "NumericCovHistoryExt", "/F/z", "1:500", "true:0", "-"))
	out := auditReply(t, s)
	if v, ok := storageOf(t, out).Get("cov_zero_tolerance"); !ok || v != nil {
		t.Errorf("cov_zero_tolerance %v", v)
	}
	if note, _ := sub(out, "storage", "cov_zero_tolerance_note").(string); !strings.Contains(note, "changeTolerance") {
		t.Errorf("note %q", note)
	}
	if sub(out, "storage", "estimated_bytes") != 9856 {
		t.Errorf("the estimate needs no tolerance: %s", pyjson.Repr(sub(out, "storage")))
	}
}

func TestHistoriesAuditFastIntervalListIsEmptyUnlessMinIntervalIsPassed(t *testing.T) {
	rows := []string{stExt("f", "NumericIntervalHistoryExt", "/F/f", "1:500", "false:5000", "-"),
		stExt("s", "NumericIntervalHistoryExt", "/F/s", "1:500", "false:900000", "-"),
		stExt("c", "NumericCovHistoryExt", "/F/c", "1:500", "true:0", "1.0")}
	out := auditReply(t, storageRig(t, true, "", rows...))
	if got := pyjson.Repr(sub(out, "storage", "fast_interval")); got != "[]" || sub(out, "storage", "min_interval") != nil {
		t.Errorf("without min_interval: %s, min_interval %v", got, sub(out, "storage", "min_interval"))
	}
	out = auditReply(t, storageRig(t, true, "", rows...), "min_interval", "1m")
	if got := pyjson.Repr(sub(out, "storage", "fast_interval")); got != "[{'history_id': '/F/f', 'ext': 'slot:/P/f/hist', 'interval': '5s'}]" ||
		sub(out, "storage", "min_interval") != "1m" {
		t.Errorf("min_interval 1m: %s", got)
	}
	if text := callFail(t, storageRig(t, true, "", rows...), "n4_histories_audit", "min_interval", "fast"); !strings.Contains(text, "min_interval must be a span such as 30s, 5m, 1h or 1d") {
		t.Errorf("bad min_interval: %s", text)
	}
}
