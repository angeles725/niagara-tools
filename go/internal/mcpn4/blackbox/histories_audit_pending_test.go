package blackbox

// n4_histories_audit pending_rename (#1294): the history extensions whose stored id differs from what
// their historyName pattern resolves to, read from a fake station's answers (the audit's one table read).

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const pendDev = "slot:/Plant/Dev/points/"

// pendExt is one history:HistoryExt row at the extension path: type, enabled, id, capacity (unlimited, so no
// count read), policy, interval, last record and the historyName pattern (the ninth column).
func pendExt(path, enabled, id, pattern string) string {
	return strings.Join([]string{path, "history:NumericIntervalHistoryExt", enabled, id, "0:0", "roll",
		"false:300000", "null", pattern}, ",")
}

// pendRig is a connected rig whose station answers the audit's table reads with exts.
func pendRig(t *testing.T, exts []string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	routeOrds(sv,
		boxstation.OrdRoute{Needle: "control:ControlPoint", Body: []byte("Slot Path\n")},
		boxstation.OrdRoute{Needle: "history:HistoryExt", Body: []byte("Slot Path,Type,Enabled,Id,Encode To String," +
			"Encode To String,Encode To String,Encode To String,Encode To String\n" + strings.Join(exts, "\n") + "\n")})
	return r, sv
}

func pendFixture() []string {
	return []string{
		pendExt(pendDev+"NewName/hist", "true", "/FakeStation/OldName", "%parent.name%"),
		pendExt(pendDev+"Lit/hist", "true", "/FakeStation/Fixed", "Fixed"),
		pendExt("slot:/Plant/NewFolder/Temp/hist", "true", "/FakeStation/OldFolder_Temp", "%parent.parent.name%_%parent.name%"),
		pendExt(pendDev+"Off/hist", "false", "/FakeStation/OldOff", "%parent.name%"),
		pendExt(pendDev+"Odd/hist", "true", "/FakeStation/Odd", "%parent.displayName%"),
		pendExt(pendDev+"Supply$20Temp/hist", "true", "/FakeStation/Supply$20Temp", "%parent.name%"),
		pendExt(pendDev+"Dash/hist", "true", "/FakeStation/Hist$2dA", "Hist-A"),
		pendExt(pendDev+"New2/hist", "true", "/FakeStation/Old2", "%parent.name%"),
	}
}

func TestHistoriesAuditListsTheExtensionsWhoseHistoryWillBeRenamed(t *testing.T) {
	t.Parallel()
	r, sv := pendRig(t, pendFixture())
	out := r.Srv.OK("n4_histories_audit", Args{})
	pending := objects(out["pending_rename"])
	if got := haPaths(out["pending_rename"], "ext"); !reflect.DeepEqual(got, []string{pendDev + "NewName/hist",
		"slot:/Plant/NewFolder/Temp/hist", pendDev + "Off/hist", pendDev + "New2/hist"}) {
		t.Fatalf("pending_rename = %v", out["pending_rename"])
	}
	want := []map[string]any{
		{"ext": pendDev + "NewName/hist", "stored_id": "/FakeStation/OldName", "resolved_id": "/FakeStation/NewName",
			"trigger": "next start of the extension", "deferred": false},
		{"ext": "slot:/Plant/NewFolder/Temp/hist", "stored_id": "/FakeStation/OldFolder_Temp",
			"resolved_id": "/FakeStation/NewFolder_Temp", "trigger": "next start of the extension", "deferred": false},
		{"ext": pendDev + "Off/hist", "stored_id": "/FakeStation/OldOff", "resolved_id": "/FakeStation/Off",
			"trigger": "next start of the extension", "deferred": true},
		{"ext": pendDev + "New2/hist", "stored_id": "/FakeStation/Old2", "resolved_id": "/FakeStation/New2",
			"trigger": "next start of the extension", "deferred": false},
	}
	if !reflect.DeepEqual(pending, want) {
		t.Errorf("pending_rename = %v, want %v", pending, want)
	}
	unresolvable := objects(out["unresolvable"])
	if len(unresolvable) != 1 || unresolvable[0]["ext"] != pendDev+"Odd/hist" ||
		unresolvable[0]["pattern"] != "%parent.displayName%" || unresolvable[0]["stored_id"] != "/FakeStation/Odd" {
		t.Errorf("unresolvable = %v", unresolvable)
	}
	counts, _ := out["counts"].(map[string]any)
	if counts["pending_rename"] != 4.0 || counts["unresolvable"] != 1.0 || counts["history_exts"] != 8.0 {
		t.Errorf("counts = %v", counts)
	}
	note, _ := out["pending_rename_note"].(string)
	for _, s := range []string{"next start", "enable", "historyName", "Update History Id", "not at the rename"} {
		if !strings.Contains(note, s) {
			t.Errorf("pending_rename_note %q lacks %q", note, s)
		}
	}
	tables := 0
	for _, ord := range ordRequests(sv) {
		if strings.HasPrefix(ord, "station:|") {
			tables++
		}
	}
	if tables != 2 {
		t.Errorf("table reads = %d in %q, want the 2 the audit already makes", tables, ordRequests(sv))
	}
}

func TestHistoriesAuditPendingRenameIsEmptyWhenEveryIdMatches(t *testing.T) {
	t.Parallel()
	r, _ := pendRig(t, []string{pendExt(pendDev+"Lit/hist", "true", "/FakeStation/Fixed", "Fixed"),
		pendExt(pendDev+"Same/hist", "true", "/FakeStation/Same", "%parent.name%")})
	out := r.Srv.OK("n4_histories_audit", Args{})
	if p, ok := out["pending_rename"].([]any); !ok || len(p) != 0 {
		t.Errorf("pending_rename = %v, want an empty list", out["pending_rename"])
	}
	if _, has := out["pending_rename_note"]; has {
		t.Errorf("pending_rename_note without a pending rename: %v", out["pending_rename_note"])
	}
}

func TestHistoriesAuditPendingRenameKeepsTheListCap(t *testing.T) {
	t.Parallel()
	var exts []string
	for i := 0; i < 101; i++ {
		exts = append(exts, pendExt(fmt.Sprintf("%sP%d/hist", pendDev, i), "true", fmt.Sprintf("/FakeStation/Old%d", i), "%parent.name%"))
	}
	r, _ := pendRig(t, exts)
	out := r.Srv.OK("n4_histories_audit", Args{})
	counts, _ := out["counts"].(map[string]any)
	if n := len(objects(out["pending_rename"])); n != 100 || counts["pending_rename"] != 101.0 {
		t.Errorf("listed %d, counted %v, want 100 of 101", n, counts["pending_rename"])
	}
	if notes := fmt.Sprint(out["notes"]); !strings.Contains(notes, "pending_rename") {
		t.Errorf("notes = %v, want the cap note naming pending_rename", out["notes"])
	}
}

func TestHistoriesAuditPendingRenameNeverGuessesAnEmptyPattern(t *testing.T) {
	t.Parallel()
	r, _ := pendRig(t, []string{pendExt(pendDev+"A/hist", "true", "/FakeStation/B", "")})
	out := r.Srv.OK("n4_histories_audit", Args{})
	counts, _ := out["counts"].(map[string]any)
	na, _ := out["not_answered"].(map[string]any)
	if counts["pending_rename"] != 0.0 || counts["unresolvable"] != 0.0 || na["history_name"] != 1.0 {
		t.Errorf("counts %v not_answered %v, want the empty pattern counted as not answered", counts, na)
	}
}

// On 4.15.6.20 an interval change leaves the old data under <name>_cfg<n> and the extension keeps its id, so a
// stored id with that suffix is no special case: it differs from the pattern like any other.
func TestHistoriesAuditPendingRenameHasNoRuleForTheCfgSuffix(t *testing.T) {
	t.Parallel()
	r, _ := pendRig(t, []string{pendExt(pendDev+"Cfg/hist", "true", "/FakeStation/Cfg_cfg0", "%parent.name%")})
	out := r.Srv.OK("n4_histories_audit", Args{})
	if got := objects(out["pending_rename"]); len(got) != 1 || got[0]["resolved_id"] != "/FakeStation/Cfg" {
		t.Errorf("pending_rename = %v", out["pending_rename"])
	}
}
