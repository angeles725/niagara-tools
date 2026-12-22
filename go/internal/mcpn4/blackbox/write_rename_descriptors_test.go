package blackbox

// n4_rename_component lists the import and export descriptors that name a history id the rename
// changes (#1297, option 1): read-only, no token, a failed read is a note.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	renameIDsCSV   = "Slot Path,Id\nslot:/Folder/NW/hist,/FakeStation/NW\nslot:/Folder/Elsewhere/hist,/FakeStation/Elsewhere\n"
	descriptorHead = "Slot Path,History Id\n"
)

// descriptorRig is renameRig whose station also answers the descriptor reads; a nil body leaves
// that read unanswered (the station then answers 404).
func descriptorRig(t *testing.T, imports, exports *string) *historyRig {
	h := renameRig(t)
	routes := []boxstation.OrdRoute{{Needle: "history:HistoryExt", Body: []byte(renameIDsCSV)}}
	if imports != nil {
		routes = append(routes, boxstation.OrdRoute{Needle: "niagaraDriver:NiagaraHistoryImport", Body: []byte(*imports)})
	}
	if exports != nil {
		routes = append(routes, boxstation.OrdRoute{Needle: "niagaraDriver:NiagaraHistoryExport", Body: []byte(*exports)})
	}
	routeOrds(h.sv, routes...)
	return h
}

func strp(s string) *string { return &s }

func noteText(dry map[string]any) string {
	var out []string
	notes, _ := planOf(dry)["notes"].([]any)
	for _, n := range notes {
		out = append(out, n.(string))
	}
	return strings.Join(out, "\n")
}

func TestRenameListsTheDescriptorsThatNameAnOldHistoryId(t *testing.T) {
	t.Parallel()
	exp := descriptorHead + "slot:/Drivers/NiagaraNetwork/Sup/Histories/NW,/FakeStation/NW\nslot:/Drivers/NiagaraNetwork/Sup/Histories/Other,/FakeStation/Other\n"
	imp := descriptorHead + "slot:/Drivers/NiagaraNetwork/Jace/Histories/NWin,/FakeStation/NW\n"
	h := descriptorRig(t, &imp, &exp)
	dry := h.Srv.Dry("n4_rename_component", renameArgs("NW"))
	notes := noteText(dry)
	for _, want := range []string{"Import/export descriptors that name a history id this rename changes (2)",
		"export /Drivers/NiagaraNetwork/Sup/Histories/NW: /FakeStation/NW -> /FakeStation/North",
		"import /Drivers/NiagaraNetwork/Jace/Histories/NWin: /FakeStation/NW -> /FakeStation/North",
		"re-point", "Supervisor keeps its old history"} {
		if !strings.Contains(notes, want) {
			t.Errorf("notes lack %q: %s", want, notes)
		}
	}
	if strings.Contains(notes, "Histories/Other") {
		t.Errorf("a descriptor of another id is listed: %s", notes)
	}
	list, _ := dry["history_descriptors"].([]any)
	if len(list) != 2 {
		t.Errorf("history_descriptors %v", dry["history_descriptors"])
	}
	if ops := objects(planOf(dry)["ops"]); len(ops) != 1 {
		t.Errorf("ops %v: the descriptor read must add no op", ops)
	}
}

func TestRenameSaysWhenNoDescriptorNamesAChangedId(t *testing.T) {
	t.Parallel()
	empty := descriptorHead
	h := descriptorRig(t, &empty, &empty)
	notes := noteText(h.Srv.Dry("n4_rename_component", renameArgs("NW")))
	if !strings.Contains(notes, "No import or export descriptor on this station names a history id this rename changes") {
		t.Errorf("notes %s", notes)
	}
}

func TestRenameADescriptorReadThatFailsIsANoteNotAnError(t *testing.T) {
	t.Parallel()
	imp := descriptorHead + "slot:/Drivers/NiagaraNetwork/Jace/Histories/NWin,/FakeStation/NW\n"
	h := descriptorRig(t, &imp, nil) // the export read is answered 404
	dry := h.Srv.Dry("n4_rename_component", renameArgs("NW"))
	notes := noteText(dry)
	if !strings.Contains(notes, "The history export descriptors could not be read") ||
		!strings.Contains(notes, "import /Drivers/NiagaraNetwork/Jace/Histories/NWin: /FakeStation/NW -> /FakeStation/North") {
		t.Errorf("notes %s", notes)
	}
	if dry["confirmation_token"] == nil {
		t.Errorf("dry %v", dry)
	}
}

func TestRenameReadsNoDescriptorWhenNoIdChangesOrTheFreezeKeepsIt(t *testing.T) {
	t.Parallel()
	empty := descriptorHead
	h := descriptorRig(t, &empty, &empty)
	h.Srv.Dry("n4_rename_component", renameArgs("Plain"))
	h.Srv.Dry("n4_rename_component", renameArgs("NW", "freeze_history_names", true))
	for _, r := range ordRequests(h.sv) {
		if strings.Contains(r, "NiagaraHistory") {
			t.Errorf("descriptor read %q though no id changes", r)
		}
	}
}
