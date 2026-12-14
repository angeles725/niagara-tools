package readtools_test

// n4_export_audit (#1197): AuditHistory and SecurityHistory each to its own CSV under the state
// dir, with the SHA-256 of each file in the reply. Fake station only.

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
)

const expAuditQ = "history:/FakeStation/AuditHistory"

// expServer is secServer with a private state dir and the audit records answered too.
func expServer(t *testing.T) (*readtoolstest.Server, string) {
	t.Helper()
	s := secServer(t, secRecords, "4", secFailures, "1")
	state := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(state, 0o700); err != nil {
		t.Fatal(err)
	}
	s.Ctx.StateDir = state
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{
		{Needle: "SecurityHistory", Body: secRecords},
		{Needle: "AuditHistory", Body: auditRecords}}
	return s, state
}

func fileOf(t *testing.T, out *pyjson.Object, history string) (*pyjson.Object, string, []byte) {
	t.Helper()
	files, _ := field(out, "files").([]any)
	for _, f := range files {
		o := f.(*pyjson.Object)
		if field(o, "history_id") == history {
			path, _ := field(o, "path").(string)
			data, _ := os.ReadFile(path)
			return o, path, data
		}
	}
	t.Fatalf("no file for %s in %s", history, pyjson.Repr(out))
	return nil, "", nil
}

func TestExportAuditWritesEachHistoryToItsOwnCsvWithItsHash(t *testing.T) {
	s, state := expServer(t)
	out := callOK(t, s, "n4_export_audit", "start", "24h")
	a, apath, adata := fileOf(t, out, "/FakeStation/AuditHistory")
	sec, spath, sdata := fileOf(t, out, "/FakeStation/SecurityHistory")
	wantAudit := "timestamp,operation,target,slot,old_value,value,user\r\n" +
		"2026-11-15T18:30:00.000-06:00,Changed,/Plant/Comp2,setpoint,\"4,5\",\"5,0\",admin\r\n" +
		"2026-11-16T09:00:00.000-06:00,Invoked,/Plant/Comp1/Control,resetFault,,,operador\r\n" +
		"2026-11-16T10:05:00.000-06:00,Changed,/Plant/Comp1/Control,overAmpsDelay,5 s,3 s,admin\r\n"
	wantSec := "timestamp,operation,user,message\r\n" +
		"2026-11-15T18:30:00.000-06:00,Login Failure,mallory,\"/ | 10.0.0.9, retry\"\r\n" +
		"2026-11-16T09:00:00.000-06:00,Login,admin,/ | 10.0.0.2\r\n" +
		"2026-11-16T09:40:00.000-06:00,Logout (Timeout),operador,/ | 10.0.0.4\r\n" +
		"2026-11-16T10:05:00.000-06:00,Login Failure,mallory,/ | 10.0.0.9\r\n"
	if string(adata) != wantAudit || string(sdata) != wantSec {
		t.Fatalf("audit file\n%q\nwant\n%q\nsecurity file\n%q\nwant\n%q", adata, wantAudit, sdata, wantSec)
	}
	dir := filepath.Join(state, "exports")
	for _, p := range []string{apath, spath} {
		info, err := os.Stat(p)
		if filepath.Dir(p) != dir || err != nil || info.Mode().Perm() != 0o600 || !strings.HasSuffix(p, ".csv") {
			t.Errorf("path %s (%v, %v), want a 0600 .csv under %s", p, info, err, dir)
		}
	}
	if apath == spath || !strings.HasPrefix(filepath.Base(apath), "FakeStation-audit-") || !strings.HasPrefix(filepath.Base(spath), "FakeStation-security-") {
		t.Errorf("names %s %s", apath, spath)
	}
	for _, c := range []struct {
		o    *pyjson.Object
		data []byte
		rows int
		cols string
		last string
	}{{a, adata, 3, "[timestamp, operation, target, slot, old_value, value, user]", "2026-11-16T10:05:00.000-06:00"},
		{sec, sdata, 4, "[timestamp, operation, user, message]", "2026-11-16T10:05:00.000-06:00"}} {
		sum := sha256.Sum256(c.data)
		if field(c.o, "sha256") != hex.EncodeToString(sum[:]) || field(c.o, "rows") != c.rows ||
			field(c.o, "bytes") != len(c.data) || field(c.o, "first_timestamp") != "2026-11-15T18:30:00.000-06:00" ||
			field(c.o, "last_timestamp") != c.last || field(c.o, "truncated") != false ||
			strings.ReplaceAll(pyjson.Str(field(c.o, "columns")), "'", "") != c.cols {
			t.Errorf("file entry %s\nfile has %d bytes", pyjson.Repr(c.o), len(c.data))
		}
	}
	if field(out, "rows_total") != 7 || field(out, "range") != "start=2026-11-15T17:00:00.000Z" ||
		!strings.Contains(pyjson.Str(field(out, "hash_note")), "not that the station's records were intact before the export") {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestExportAuditCutAtMaxRowsSaysSoAndNamesTheOldestRecordItHolds(t *testing.T) {
	s, _ := expServer(t)
	out := callOK(t, s, "n4_export_audit", "max_rows", pyjson.IntLiteral("2"))
	for _, h := range []string{"/FakeStation/AuditHistory", "/FakeStation/SecurityHistory"} {
		f, _, data := fileOf(t, out, h)
		if field(f, "truncated") != true || field(f, "rows") != 2 || strings.Count(string(data), "\r\n") != 3 ||
			!strings.Contains(pyjson.Str(field(f, "note")), "oldest record it holds is "+pyjson.Str(field(f, "first_timestamp"))) {
			t.Errorf("%s: %s", h, pyjson.Repr(f))
		}
	}
	f, _, data := fileOf(t, out, "/FakeStation/SecurityHistory") // the newest two, oldest first
	if field(f, "first_timestamp") != "2026-11-16T09:40:00.000-06:00" || !strings.Contains(string(data), "Logout (Timeout)") ||
		strings.Contains(string(data), "Login,admin") {
		t.Errorf("%s\n%s", pyjson.Repr(f), data)
	}
}

func TestExportAuditRefusesABadRangeBeforeAnyRequestAndWritesNothing(t *testing.T) {
	for _, kv := range [][]any{{"period", "today", "start", "24h"}, {"start", "yesterday"}} {
		s, state := expServer(t)
		text := callFail(t, s, "n4_export_audit", kv...)
		if _, err := os.Stat(filepath.Join(state, "exports")); len(sent(s)) != 0 || err == nil {
			t.Errorf("%v: sent %v, exports dir err %v: %s", kv, sent(s), err, text)
		}
	}
	s, _ := expServer(t)
	for _, kv := range [][]any{{"period", "fortnight"}, {"path", "/etc/x"}, {"output_file", "x.csv"}, {"max_rows", pyjson.IntLiteral("0")}} {
		rpcError(t, s, "n4_export_audit", kv...)
	}
}

func TestExportAuditASecurityHistoryTheStationLacksIsANoteAndTheAuditFileIsStillWritten(t *testing.T) {
	s, state := expServer(t)
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{{Needle: "SecurityHistory", Code: 400}, {Needle: "AuditHistory", Body: auditRecords}}
	out := callOK(t, s, "n4_export_audit")
	sec, _ := fieldFile(out, "/FakeStation/SecurityHistory")
	if field(sec, "path") != nil || field(sec, "sha256") != nil || field(sec, "rows") != 0 ||
		!strings.Contains(pyjson.Str(field(sec, "note")), "SecurityAuditHistorySource") {
		t.Errorf("security entry %s", pyjson.Repr(sec))
	}
	if _, _, data := fileOf(t, out, "/FakeStation/AuditHistory"); len(data) == 0 {
		t.Errorf("no audit file: %s", pyjson.Repr(out))
	}
	entries, _ := os.ReadDir(filepath.Join(state, "exports"))
	if len(entries) != 1 {
		t.Errorf("%d files written, want 1", len(entries))
	}
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{{Needle: "History", Code: 400}}
	callFail(t, s, "n4_export_audit")
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{{Needle: "History", Code: 401}}
	callFail(t, s, "n4_export_audit")
	if entries, _ = os.ReadDir(filepath.Join(state, "exports")); len(entries) != 1 {
		t.Errorf("a failed export left %d files, want the 1 of before", len(entries))
	}
}

func fieldFile(out *pyjson.Object, history string) (*pyjson.Object, bool) {
	files, _ := field(out, "files").([]any)
	for _, f := range files {
		if o := f.(*pyjson.Object); field(o, "history_id") == history {
			return o, true
		}
	}
	return nil, false
}

func TestExportAuditReadsTheStationOnlyWithFixedQueries(t *testing.T) {
	s, _ := expServer(t)
	callOK(t, s, "n4_export_audit", "period", "today")
	want := []string{
		"history:/FakeStation/AuditHistory?period=today|bql:select timestamp.encodeToString, operation, target, slotName, oldValue, value, userName order by timestamp desc|view:file:ITableToCsv",
		"history:/FakeStation/SecurityHistory?period=today|bql:select timestamp.encodeToString, operation, userName, message order by timestamp desc|view:file:ITableToCsv"}
	if got := sent(s); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("ORDs sent\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestExportAuditPrefixesAFormulaCellAndTheHashIsOfTheFileAsWritten(t *testing.T) {
	s, _ := expServer(t)
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{
		{Needle: "SecurityHistory", Body: secRecords},
		{Needle: "AuditHistory", Body: "Encode To String,Operación,Destino,Nombre de ranura,Valor anterior,Valor,Usuario\n" +
			"2026-11-16T10:05:00.000-06:00,Changed,/Plant/Comp1,setpoint,-3.5,=1+1,@admin\n"}}
	out := callOK(t, s, "n4_export_audit")
	f, _, data := fileOf(t, out, "/FakeStation/AuditHistory")
	want := "timestamp,operation,target,slot,old_value,value,user\r\n" +
		"2026-11-16T10:05:00.000-06:00,Changed,/Plant/Comp1,setpoint,-3.5,'=1+1,'@admin\r\n"
	sum := sha256.Sum256(data)
	if string(data) != want || field(f, "sha256") != hex.EncodeToString(sum[:]) || field(f, "bytes") != len(data) {
		t.Errorf("file %q, want %q\nentry %s", data, want, pyjson.Repr(f))
	}
}
