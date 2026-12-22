package blackbox

// n4_histories_audit orphaned (#1295): the histories of the station's local history database that no
// extension holds, from a fake station's answers. The ids come from the links of the localHistory spy page
// (one extra read, not an ORD), the record counts from its table when it has a row, else one count read.

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	orphDev    = "slot:/Plant/"
	orphLastQ  = "select timestamp.encodeToString, value.encodeToString, status order by timestamp desc"
	orphLastTS = "2026-11-02T10:00:00.000Z"
)

// orphServices are the histories services and modules write (no extension records into them): the log, the audit
// trail, the security audit, a batch job history and a vendor event history. Their records carry no status.
var orphServices = []string{"LogHistory", "AuditHistory", "SecurityHistory", "DeviceStepHistoryRecord",
	"ArmaturaOne_ArmaturaOneServer_Eventos"}

// orphExts are the extensions of the fake station: Temp and Cfg enabled (an interval change left Cfg's old
// data in Cfg_cfg0), Off disabled.
func orphExts() []string {
	row := func(point, enabled, id string) string {
		return pendExt(orphDev+point+"/hist", enabled, id, "%parent.name%")
	}
	return []string{row("Temp", "true", "/FakeStation/Temp"), row("Off", "false", "/FakeStation/Off"),
		row("Cfg", "true", "/FakeStation/Cfg")}
}

// orphPage is a localHistory page: a link for each of names and a table row ("name,records") for each of rows.
func orphPage(names, rows []string) []byte {
	var b strings.Builder
	b.WriteString("<html><body><table><tr><th colspan='2'>LocalHistoryDatabase</th></tr><tr><td>dbDir</td><td>file:^history</td></tr></table>")
	b.WriteString("<table><tr><th>Name</th><th>Records</th><th>Total Appends</th><th>Header Writes</th><th>Page Writes</th></tr>")
	for _, row := range rows {
		name, records, _ := strings.Cut(row, ",")
		fmt.Fprintf(&b, "<tr><td><a href='/ord?spy:/localHistory/%s'>%s</a></td><td>%s</td><td>1</td><td>1</td><td>1</td></tr>", name, name, records)
	}
	b.WriteString("</table><ul>")
	for _, n := range names {
		fmt.Fprintf(&b, "<li><a href='/ord?spy:/localHistory/%s'>%s</a></li>", n, n)
	}
	b.WriteString("</ul></body></html>")
	return []byte(b.String())
}

func orphNames() []string {
	return append([]string{"Temp", "Off", "Gone", "Cfg", "Cfg_cfg0", "Closed", "Empty", "Odd"}, orphServices...)
}

// orphRows are the table rows of the page: Closed, Empty and Odd were opened since boot too late to have one.
func orphRows() []string {
	rows := []string{"Temp,500", "Gone,120", "Cfg_cfg0,40"}
	for i, n := range orphServices {
		rows = append(rows, fmt.Sprintf("%s,%d", n, 1000*(i+1)))
	}
	return rows
}

// orphProbe is the answer of the last-record read: a trend record (value and status), or one of a service
// history (no status).
func orphProbe(ts string, trend bool) []byte {
	if trend {
		return []byte("Timestamp,Value,Status\n" + ts + ",21.5,{ok}\n")
	}
	return []byte("Timestamp,Value,Status\n" + ts + ",NULL,NULL\n")
}

// orphRig is a connected rig whose station answers the table reads, the localHistory page (nil: no page, 404)
// and the reads of each of Gone, Cfg_cfg0 (last record) and Closed (count and last record).
func orphRig(t *testing.T, page []byte) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	routes := []boxstation.OrdRoute{
		{Needle: "control:ControlPoint", Body: []byte("Slot Path\n")},
		{Needle: "history:HistoryExt", Body: []byte("Slot Path,Type,Enabled,Id,Encode To String,Encode To String," +
			"Encode To String,Encode To String,Encode To String\n" + strings.Join(orphExts(), "\n") + "\n")},
		boxstation.OrdRoute{Needle: "history:/FakeStation/Closed|bql:select count(*)", Body: []byte("count(toString)\n7\n")},
		boxstation.OrdRoute{Needle: "history:/FakeStation/Gone|bql:" + orphLastQ, Body: orphProbe(orphLastTS, true)},
		boxstation.OrdRoute{Needle: "history:/FakeStation/Cfg_cfg0|bql:" + orphLastQ, Body: orphProbe("2026-11-01T09:00:00.000Z", true)},
		boxstation.OrdRoute{Needle: "history:/FakeStation/Closed|bql:" + orphLastQ, Body: orphProbe("2026-10-01T09:00:00.000Z", true)},
		boxstation.OrdRoute{Needle: "history:/FakeStation/Empty|bql:" + orphLastQ, Body: []byte("Timestamp,Value,Status\n")},
		boxstation.OrdRoute{Needle: "history:/FakeStation/Odd|bql:" + orphLastQ, Body: []byte("Timestamp,Value,Status\n" + orphLastTS + ",1,running\n")}}
	for _, n := range orphServices {
		routes = append(routes, boxstation.OrdRoute{Needle: "history:/FakeStation/" + n + "|bql:" + orphLastQ, Body: orphProbe(orphLastTS, false)})
	}
	routeOrds(sv, routes...)
	if page != nil {
		shxServeSpy(sv, "localHistory", boxstation.SpyPage{Body: page})
	}
	return r, sv
}

func orphStandard(t *testing.T) (*Rig, *boxstation.Servlets) {
	return orphRig(t, orphPage(orphNames(), orphRows()))
}

func TestHistoriesAuditListsTheHistoriesNoExtensionHolds(t *testing.T) {
	t.Parallel()
	r, sv := orphStandard(t)
	out := r.Srv.OK("n4_histories_audit", Args{})
	orphans := objects(out["orphaned"])
	want := []map[string]any{
		{"id": "/FakeStation/Gone", "records": 120.0, "last_record": orphLastTS, "source_path": nil},
		{"id": "/FakeStation/Cfg_cfg0", "records": 40.0, "last_record": "2026-11-01T09:00:00.000Z",
			"source_path": nil, "config_split_of": "/FakeStation/Cfg"},
		{"id": "/FakeStation/Closed", "records": 7.0, "last_record": "2026-10-01T09:00:00.000Z", "source_path": nil},
	}
	// the names with a table row come first, in page order, then the others
	if len(orphans) != 5 || !reflect.DeepEqual(orphans[:2], want[:2]) || !reflect.DeepEqual(orphans[2], want[2]) {
		t.Fatalf("orphaned = %v, want Gone, Cfg_cfg0, Closed, then two kept for their record type", orphans)
	}
	// a history whose record type cannot be told stays orphaned, with the reason
	for i, id := range []string{"/FakeStation/Empty", "/FakeStation/Odd"} {
		if note, _ := orphans[3+i]["read_note"].(string); orphans[3+i]["id"] != id || !strings.Contains(note, "record type") {
			t.Errorf("orphaned[%d] = %v, want %s kept with a read_note about the record type", 3+i, orphans[3+i], id)
		}
	}
	services := objects(out["service_histories"])
	if len(services) != len(orphServices) {
		t.Fatalf("service_histories = %v, want %d", out["service_histories"], len(orphServices))
	}
	for i, n := range orphServices {
		if !reflect.DeepEqual(services[i], map[string]any{"id": "/FakeStation/" + n, "records": float64(1000 * (i + 1))}) {
			t.Errorf("service_histories[%d] = %v", i, services[i])
		}
	}
	if note, _ := out["service_histories_note"].(string); !strings.Contains(note, "service") || !strings.Contains(note, "extension") {
		t.Errorf("service_histories_note = %q", out["service_histories_note"])
	}
	if _, has := out["imported_histories"]; has {
		t.Errorf("imported_histories = %v: the page cannot tell imported histories apart", out["imported_histories"])
	}
	counts, _ := out["counts"].(map[string]any)
	if counts["orphaned"] != 5.0 || counts["service_histories"] != 5.0 {
		t.Errorf("counts = %v", counts)
	}
	note, _ := out["orphaned_note"].(string)
	for _, s := range []string{"history limit", "adopt", "silent", "source_path", "imported"} {
		if !strings.Contains(note, s) {
			t.Errorf("orphaned_note %q lacks %q", note, s)
		}
	}
	if _, has := out["not_checked"]; has || out["truncated"] != false {
		t.Errorf("not_checked %v truncated %v", out["not_checked"], out["truncated"])
	}
	// 2 tables; 10 candidates, each one last-record read, and one count (only Closed, Empty and Odd have no table row: 3); 1 spy page
	if n := len(ordRequests(sv)); n != 15 || out["requests"] != 16.0 {
		t.Errorf("station requests %d, requests %v, want 15 and 16", n, out["requests"])
	}
	if spy := shxSpyRequests(sv); len(spy) != 1 || !strings.Contains(spy[0], "localHistory") {
		t.Errorf("spy requests = %q, want the one localHistory page", spy)
	}
}

func TestHistoriesAuditReportsAnOrphanWhoseReadsFailWithoutGuessing(t *testing.T) {
	t.Parallel()
	r, _ := orphRig(t, orphPage([]string{"Temp", "Lost"}, nil))
	out := r.Srv.OK("n4_histories_audit", Args{})
	orphans := objects(out["orphaned"])
	if len(orphans) != 1 || orphans[0]["id"] != "/FakeStation/Lost" || orphans[0]["records"] != nil ||
		orphans[0]["last_record"] != nil || orphans[0]["read_note"] == nil {
		t.Errorf("orphaned = %v, want records and last_record null with a read_note", orphans)
	}
}

func TestHistoriesAuditOrphanedIsNotCheckedWhenThePageCannotBeRead(t *testing.T) {
	t.Parallel()
	for name, rig := range map[string]func() (*Rig, *boxstation.Servlets){
		"no page": func() (*Rig, *boxstation.Servlets) { return orphRig(t, nil) },
		"forbidden": func() (*Rig, *boxstation.Servlets) {
			r, sv := orphRig(t, nil)
			shxServeSpy(sv, "localHistory", boxstation.SpyPage{Status: 403})
			return r, sv
		},
		"empty page": func() (*Rig, *boxstation.Servlets) { return orphRig(t, orphPage(nil, nil)) },
	} {
		r, _ := rig()
		out := r.Srv.OK("n4_histories_audit", Args{})
		nc, _ := out["not_checked"].(map[string]any)
		reason, _ := nc["orphaned"].(string)
		counts, _ := out["counts"].(map[string]any)
		if v, has := out["orphaned"]; !has || v != nil || reason == "" || counts["orphaned"] != nil {
			t.Errorf("%s: orphaned %v not_checked %v counts.orphaned %v, want null with a reason", name, out["orphaned"], nc, counts["orphaned"])
		}
	}
}

func TestHistoriesAuditOrphanedNeedsTheWholeStationAndEveryExtension(t *testing.T) {
	t.Parallel()
	for name, args := range map[string]Args{"base below the root": {"base": "station:|slot:/Plant"},
		"extension read cut": {"max_histories": 2}} {
		r, sv := orphStandard(t)
		out := r.Srv.OK("n4_histories_audit", args)
		nc, _ := out["not_checked"].(map[string]any)
		if v, has := out["orphaned"]; !has || v != nil || nc["orphaned"] == nil {
			t.Errorf("%s: orphaned %v not_checked %v", name, out["orphaned"], nc)
		}
		if spy := shxSpyRequests(sv); len(spy) != 0 {
			t.Errorf("%s: the history page was read anyway: %q", name, spy)
		}
	}
}

func TestHistoriesAuditOrphanedKeepsTheListCap(t *testing.T) {
	t.Parallel()
	names := []string{"Temp"}
	for i := 0; i < 101; i++ {
		names = append(names, fmt.Sprintf("G%d", i))
	}
	r, sv := orphRig(t, orphPage(names, nil))
	routeOrds(sv,
		boxstation.OrdRoute{Needle: "control:ControlPoint", Body: []byte("Slot Path\n")},
		boxstation.OrdRoute{Needle: "history:HistoryExt", Body: []byte("Slot Path,Type,Enabled,Id,Encode To String," +
			"Encode To String,Encode To String,Encode To String,Encode To String\n" + orphExts()[0] + "\n")},
		boxstation.OrdRoute{Needle: "select count(*)", Body: []byte("count(toString)\n5\n")},
		boxstation.OrdRoute{Needle: orphLastQ, Body: orphProbe(orphLastTS, true)})
	out := r.Srv.OK("n4_histories_audit", Args{})
	counts, _ := out["counts"].(map[string]any)
	if n := len(objects(out["orphaned"])); n != 100 || counts["orphaned"] != 101.0 {
		t.Errorf("listed %d, counted %v, want 100 of 101", n, counts["orphaned"])
	}
	if !strings.Contains(fmt.Sprint(out["notes"]), "orphaned") {
		t.Errorf("notes = %v, want the cap note naming orphaned", out["notes"])
	}
	if reads := len(ordRequests(sv)); reads != 2+202 {
		t.Errorf("station requests = %d, want 2 tables + a count and a last record for each of the 101 candidates", reads)
	}
}
