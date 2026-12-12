package readtools_test

// #1219: beside an Invoked active / inactive / override row, n4_read_audit shows the duration the station
// could apply (WritableSupport.override cuts a request of 0 or above the limit to maxOverrideDuration,
// control-rt :223-233; the record keeps the argument as sent, CoSM:1366), and every reply states what the
// audit never records.

import (
	"os"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
)

const (
	pointOrd = "station:|slot:/Plant/Sw"
	otherOrd = "station:|slot:/Plant/Fan"
	// auditNever is the fixed note of every reply: the README and the tool description say it too.
	auditNever = "changes made by links, schedules, timers, programs, driver reads, an override that expires, and ping write no audit record"
)

func overrideRow(ts, target, slot, value string) string {
	return ts + ",Invoked," + target + "," + slot + ",," + value + ",admin\n"
}

// tree is a loaded point: its facets property when facets is not "", at depth 1.
func tree(facets string) *pyjson.Object {
	n := obj("", obj("h", "5", "t", "control:BooleanWritable"))
	if facets != "" {
		n.Set("facets", obj("t", "baja:Facets", "v", facets))
	}
	return n
}

func obj(kv ...any) *pyjson.Object {
	o := pyjson.NewObject()
	for i := 0; i < len(kv); i += 2 {
		o.Set(kv[i].(string), kv[i+1])
	}
	return o
}

func sysInfoTree(sysInfo string) *pyjson.Object {
	n := obj("", obj("h", "1", "t", "baja:Station"))
	if sysInfo != "" {
		n.Set("sysInfo", obj("t", "baja:Facets", "v", sysInfo))
	}
	return n
}

func overrideOf(t *testing.T, out *pyjson.Object, i int) any {
	t.Helper()
	row := auditRows(t, out)[i].(*pyjson.Object)
	v, has := row.Get("override")
	if !has {
		return "<absent>"
	}
	return v
}

func TestReadAuditShowsTheDurationTheStationCouldApply(t *testing.T) {
	for _, tc := range []struct {
		name, value, pointFacets, sysInfo string
		want                              string
	}{
		{"permanent on a 60 s facet", "permanent", "maxOverrideDuration=r:60000", "",
			"{'requested': 'permanent', 'max_override_duration': 60000, 'applied_duration': 60000, 'source': 'the point's facets', 'basis': 'as configured now'}"},
		{"permanent, no facet, no Sys Info limit", "permanent", "", "",
			"{'requested': 'permanent', 'max_override_duration': None, 'applied_duration': 'permanent', 'source': 'none', 'basis': 'as configured now'}"},
		{"a duration under the limit keeps it", "30 seconds", "maxOverrideDuration=r:60000", "",
			"{'requested': 30000, 'max_override_duration': 60000, 'applied_duration': 30000, 'source': 'the point's facets', 'basis': 'as configured now'}"},
		{"a duration over the limit is cut", "2 minutes", "maxOverrideDuration=r:60000", "",
			"{'requested': 120000, 'max_override_duration': 60000, 'applied_duration': 60000, 'source': 'the point's facets', 'basis': 'as configured now'}"},
		{"no facet on the point: the station's Sys Info", "permanent", "", "maxOverrideDuration=r:90000",
			"{'requested': 'permanent', 'max_override_duration': 90000, 'applied_duration': 90000, 'source': 'the station's sysInfo facets', 'basis': 'as configured now'}"},
		{"the point's facet wins over Sys Info", "permanent", "maxOverrideDuration=r:60000", "maxOverrideDuration=r:90000",
			"{'requested': 'permanent', 'max_override_duration': 60000, 'applied_duration': 60000, 'source': 'the point's facets', 'basis': 'as configured now'}"},
		{"a facet of 0 is no limit", "permanent", "maxOverrideDuration=r:0", "maxOverrideDuration=r:90000",
			"{'requested': 'permanent', 'max_override_duration': 0, 'applied_duration': 'permanent', 'source': 'the point's facets', 'basis': 'as configured now'}"},
		{"a plain millisecond count", "45000", "maxOverrideDuration=r:60000", "",
			"{'requested': 45000, 'max_override_duration': 60000, 'applied_duration': 45000, 'source': 'the point's facets', 'basis': 'as configured now'}"},
	} {
		s := auditServer(t, auditHeader+overrideRow("2026-11-16T10:05:00.000-06:00", "/Plant/Sw", "active", tc.value), "1")
		s.Station.Trees = map[string]*pyjson.Object{pointOrd: tree(tc.pointFacets), "station:|slot:/": sysInfoTree(tc.sysInfo)}
		out := callOK(t, s, "n4_read_audit")
		want := strings.ReplaceAll(tc.want, "'the point's facets'", `"the point's facets"`)
		want = strings.ReplaceAll(want, "'the station's sysInfo facets'", `"the station's sysInfo facets"`)
		if got := pyjson.Repr(overrideOf(t, out, 0)); got != want {
			t.Errorf("%s:\n got %s\nwant %s", tc.name, got, want)
		}
	}
}

// A NumericOverride's record holds the number in the station's locale, " : ", then the duration text. Live on
// Prueba_4_15 (4.15.6.20): override with duration_ms 30000 gave the value "12,0 : 30 seconds" and the old
// value " - {null} (Out = - {null} @ def)". "12,0 : permanent" is read from the code (BOverride prints
// "permanent" for 0), not seen live.
func TestReadAuditReadsTheValueOfANumericOverrideRow(t *testing.T) {
	for _, tc := range []struct{ name, value, want string }{
		{"the live string", "12,0 : 30 seconds",
			`{'requested': 30000, 'requested_value': '12,0', 'max_override_duration': 60000, 'applied_duration': 30000, 'source': "the point's facets", 'basis': 'as configured now'}`},
		{"permanent (from the code)", "12,0 : permanent",
			`{'requested': 'permanent', 'requested_value': '12,0', 'max_override_duration': 60000, 'applied_duration': 60000, 'source': "the point's facets", 'basis': 'as configured now'}`},
		{"the last separator counts", "a : b : 2 minutes",
			`{'requested': 120000, 'requested_value': 'a : b', 'max_override_duration': 60000, 'applied_duration': 60000, 'source': "the point's facets", 'basis': 'as configured now'}`},
	} {
		row := "2026-11-16T10:05:00.000-06:00,Invoked,/Plant/Sw,override,\" - {null} (Out = - {null} @ def)\",\"" + tc.value + "\",admin\n"
		s := auditServer(t, auditHeader+row, "1")
		s.Station.Trees = map[string]*pyjson.Object{pointOrd: tree("maxOverrideDuration=r:60000"), "station:|slot:/": sysInfoTree("")}
		out := callOK(t, s, "n4_read_audit")
		if got := pyjson.Repr(overrideOf(t, out, 0)); got != tc.want {
			t.Errorf("%s:\n got %s\nwant %s", tc.name, got, tc.want)
		}
	}
	// a text after the separator that is no duration is still not guessed
	s := auditServer(t, auditHeader+overrideRow("2026-11-16T10:05:00.000-06:00", "/Plant/Sw", "override", `"12,0 : soon"`), "1")
	out := callOK(t, s, "n4_read_audit")
	row := auditRows(t, out)[0].(*pyjson.Object)
	if v, has := row.Get("override"); !has || v != nil || !strings.Contains(pyjson.Str(field(row, "override_note")), "12,0 : soon") {
		t.Errorf("row %s", pyjson.Repr(row))
	}
}

func TestReadAuditSaysWhenTheTargetOfAnOverrideIsGone(t *testing.T) {
	s := auditServer(t, auditHeader+overrideRow("2026-11-16T10:05:00.000-06:00", "/Plant/Sw", "override", "permanent"), "1")
	s.Station.Trees = map[string]*pyjson.Object{pointOrd: nil, "station:|slot:/": sysInfoTree("")}
	out := callOK(t, s, "n4_read_audit")
	row := auditRows(t, out)[0].(*pyjson.Object)
	if v, has := row.Get("override"); !has || v != nil {
		t.Errorf("override = %v (present %v), want null", v, has)
	}
	if note := pyjson.Str(field(row, "override_note")); !strings.Contains(note, "/Plant/Sw") || !strings.Contains(note, "no such component") {
		t.Errorf("override_note = %q", note)
	}
}

// A limit the tool cannot read is unknown, not a guess.
func TestReadAuditDoesNotGuessAnUnreadableLimit(t *testing.T) {
	s := auditServer(t, auditHeader+overrideRow("2026-11-16T10:05:00.000-06:00", "/Plant/Sw", "inactive", "permanent"), "1")
	s.Station.Trees = map[string]*pyjson.Object{pointOrd: tree(""), "station:|slot:/": nil}
	out := callOK(t, s, "n4_read_audit")
	want := `{'requested': 'permanent', 'max_override_duration': None, 'applied_duration': None, 'source': 'not read', 'basis': 'as configured now'}`
	if got := pyjson.Repr(overrideOf(t, out, 0)); got != want {
		t.Errorf("override = %s\nwant %s", got, want)
	}
	if !strings.Contains(pyjson.Str(field(auditRows(t, out)[0].(*pyjson.Object), "override_note")), "sysInfo") {
		t.Errorf("row %s", pyjson.Repr(auditRows(t, out)[0]))
	}
}

// Other rows are unchanged and no facet is read for them; a target is read once.
func TestReadAuditReadsFacetsOnlyForOverrideRowsOnceEach(t *testing.T) {
	body := auditHeader +
		overrideRow("2026-11-16T10:05:00.000-06:00", "/Plant/Sw", "active", "permanent") +
		overrideRow("2026-11-16T10:04:00.000-06:00", "/Plant/Sw", "inactive", "30 seconds") +
		overrideRow("2026-11-16T10:03:00.000-06:00", "/Plant/Fan", "override", "permanent") +
		"2026-11-16T10:02:00.000-06:00,Changed,/Plant/Sw,overAmpsDelay,5 s,3 s,admin\n" +
		"2026-11-16T10:01:00.000-06:00,Invoked,/Plant/Sw,resetFault,,,admin\n" +
		"2026-11-16T10:00:00.000-06:00,Invoked,/Plant/Sw,active,,,admin\n" // no value: nothing to explain
	s := auditServer(t, body, "6")
	s.Station.Trees = map[string]*pyjson.Object{pointOrd: tree("maxOverrideDuration=r:60000"),
		otherOrd: tree("maxOverrideDuration=r:20000"), "station:|slot:/": sysInfoTree("")}
	before := s.Station.Requests
	out := callOK(t, s, "n4_read_audit")
	if got := s.Station.Requests - before; got != 2 {
		t.Errorf("%d loads, want 2 (one per distinct target; Sys Info not read: both have a facet)", got)
	}
	for i, has := range []bool{true, true, true, false, false, false} {
		if v := overrideOf(t, out, i); (v != "<absent>") != has {
			t.Errorf("row %d: override = %v, want present %v", i, v, has)
		}
	}
	if got := pyjson.Repr(field(auditRows(t, out)[2].(*pyjson.Object), "override")); !strings.Contains(got, "'applied_duration': 20000") {
		t.Errorf("Fan override = %s", got)
	}
}

func TestReadAuditRepliesCarryTheFixedNoteOfWhatTheAuditNeverRecords(t *testing.T) {
	for name, body := range map[string]string{"rows": auditRecords, "no rows": auditHeader} {
		s := auditServer(t, body, "3")
		out := callOK(t, s, "n4_read_audit")
		if got := field(out, "note"); got != auditNever {
			t.Errorf("%s: note = %v", name, got)
		}
	}
	// the README and the tool description say the same text
	readme, err := os.ReadFile("../../../../mcp-n4-kit/README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(strings.Fields(string(readme)), " "), auditNever) {
		t.Error("the README lacks the audit note")
	}
	registry, err := os.ReadFile("../registry/registry.json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(registry), auditNever) {
		t.Error("the tool description lacks the audit note")
	}
}

var _ = readtoolstest.Password
