package blackbox

// The order of the inverse of a rename with history updates, and of a weekly or multi-part schedule
// change, that stops halfway: the sent ops' entries in the planned order, the op in doubt apart and
// nothing of an op never sent (#1787).

import (
	"errors"
	"strconv"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// stoppedAt runs tool through its dry run and an execution that fails at the k-th call named key.
// It returns the planned inverse of the dry run and the error text.
func stoppedAt(t *testing.T, r *Rig, tool string, args Args, key string, k int) ([]map[string]any, string) {
	t.Helper()
	dry := r.Srv.Dry(tool, args)
	calls := 0
	r.Station.SetFaults(boxstation.Faults{Refuse: func(_ *boxstation.Station, sck string, _ map[string]any) error {
		if sck != key {
			return nil
		}
		if calls++; calls == k {
			return errors.New("boom")
		}
		return nil
	}})
	return objects(planOf(dry)["inverse"]), r.Srv.Err(tool, Execute(args, dry["confirmation_token"]))
}

// wantListed checks the sent inverse and the one of op k in doubt against entries of the planned one.
func wantListed(t *testing.T, text string, planned []map[string]any, k int, doubt int, sent ...int) {
	t.Helper()
	want := []map[string]any{}
	for _, i := range sent {
		want = append(want, planned[i])
	}
	if got := listAfter(t, text, sentMarker); jsonText(got) != jsonText(want) {
		t.Errorf("sent inverse = %s\nwant %s\n%s", jsonText(got), jsonText(want), text)
	}
	got := listAfter(t, text, "Inverse of op "+strconv.Itoa(k)+doubtSuffix)
	if jsonText(got) != jsonText([]map[string]any{planned[doubt]}) {
		t.Errorf("inverse in doubt = %s\nwant %s\n%s", jsonText(got), jsonText(planned[doubt]), text)
	}
}

// historyPairRig is two folders, NW and SE, each with a history extension whose id follows the
// folder's name, on a station that runs updateHistoryId.
func historyPairRig(t *testing.T) *historyRig {
	csv := "Slot Path,Id\nslot:/Folder/NW/hist,/FakeStation/NW\nslot:/Folder/SE/hist,/FakeStation/SE\n"
	h := newHistoryRig(t, csv)
	for _, name := range []string{"NW", "SE"} {
		ext := h.Add(h.Add("3", name, "baja:Folder").Handle, "hist", "history:NumericIntervalHistoryExt")
		h.Set(ext.Handle, "historyName", map[string]any{"nm": "p", "t": "baja:Format", "v": "%parent.name%"})
	}
	routeOrds(h.sv,
		boxstation.OrdRoute{Needle: "history:HistoryExt", Body: []byte(csv)},
		boxstation.OrdRoute{Needle: "bql:select count(*)", Body: []byte("count(toString)\n42\n")},
		boxstation.OrdRoute{Needle: "niagaraDriver:", Body: []byte(descriptorHead)})
	h.Station.Do(func(st *boxstation.Station) {
		st.Respond = func(_ *boxstation.Station, action string, _ *boxstation.Node) (any, bool) {
			return nil, action == "updateHistoryId"
		}
	})
	return h
}

func pairArgs(extra string) Args {
	return Args{"items": []any{renameItem("NW", "North"), renameItem("SE", "South")}, extra: true}
}

// Ops: rename NW, rename SE, update NW, update SE. Inverse: SE back, NW back, update NW, update SE.
func TestARenameStoppedAtAHistoryUpdateListsBothRenamesBackAndTheFirstUpdate(t *testing.T) {
	t.Parallel()
	h := historyPairRig(t)
	planned, text := stoppedAt(t, h.Rig, "n4_rename_component", pairArgs("update_history_ids"), "invokeAction", 2)
	if len(planned) != 4 || planned[0]["nm"] != "r" || planned[2]["ssc"] != "invokeAction" {
		t.Fatalf("planned inverse %v", planned)
	}
	wantListed(t, text, planned, 4, 3, 0, 1, 2)
}

func TestARenameWithHistoryUpdatesStoppedAtARenameListsNoUpdate(t *testing.T) {
	t.Parallel()
	h := historyPairRig(t)
	planned, text := stoppedAt(t, h.Rig, "n4_rename_component", pairArgs("update_history_ids"), "syncTo", 2)
	wantListed(t, text, planned, 2, 0, 1)
}

// Ops: freeze NW, freeze SE, rename NW, rename SE. Inverse: SE back, NW back, thaw NW, thaw SE.
func TestARenameWithFrozenNamesStoppedAtTheSecondRenameListsTheRenameBackAndBothThaws(t *testing.T) {
	t.Parallel()
	h := historyPairRig(t)
	planned, text := stoppedAt(t, h.Rig, "n4_rename_component", pairArgs("freeze_history_names"), "syncTo", 4)
	if len(planned) != 4 || planned[0]["nm"] != "r" || planned[2]["nm"] != "s" {
		t.Fatalf("planned inverse %v", planned)
	}
	wantListed(t, text, planned, 4, 0, 1, 2, 3)
}

func twoDays() map[string]any {
	return map[string]any{
		"sunday": []any{map[string]any{"start": "00:00", "end": "24:00", "value": true}},
		"monday": []any{map[string]any{"start": "08:00", "end": "12:00", "value": true}}}
}

func TestAHalfSentWeeklyChangeListsTheDaysAlreadySentOnly(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	planned, text := stoppedAt(t, r, "n4_set_schedule", setSchedule("BoolSch", Args{"weekly": twoDays()}), "syncTo", 2)
	if len(planned) != 2 {
		t.Fatalf("planned inverse %v", planned)
	}
	wantListed(t, text, planned, 2, 1, 0)
}

// Parts in plan order: two days, then the default output.
func TestAHalfSentMultiPartScheduleChangeListsThePartsAlreadySentOnly(t *testing.T) {
	t.Parallel()
	r := scheduleWriteRig(t)
	args := setSchedule("BoolSch", Args{"weekly": twoDays(), "default_output": true})
	planned, text := stoppedAt(t, r, "n4_set_schedule", args, "syncTo", 3)
	if len(planned) != 3 {
		t.Fatalf("planned inverse %v", planned)
	}
	wantListed(t, text, planned, 3, 2, 0, 1)
}
