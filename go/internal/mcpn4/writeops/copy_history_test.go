package writeops_test

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// #1298: a history extension copied with its point arrives disabled with no id; the plan says so
// and flags the id the copy would resolve to when it is enabled, if the station already holds it.

const (
	pointsFolder = "station:|slot:/Points"
	otherFolder  = "station:|slot:/Other"
	heldIDs      = "Slot Path,Id\nslot:/Points/Pt/hist,/FakeStation/Pt\nslot:/Points/Pt/lit,/FakeStation/Fixed\n"
)

// historyTypes adds the history extension contracts, enabled and historyConfig/id flagged
// default-on-clone as BHistoryExt declares them.
func historyTypes(types *pyjson.Object) {
	types.Set("history:NumericIntervalHistoryExt", obj("c", []any{}, "p", "history:HistoryExt"))
	types.Set("history:HistoryExt", obj("p", "baja:Component", "c", []any{
		obj("st", "p", "n", "status", "f", "rt", "v", obj("nm", "p", "t", "baja:Status", "v", "0")),
		obj("st", "p", "n", "enabled", "f", "d", "v", obj("nm", "p", "t", "baja:Boolean", "v", "false")),
		obj("st", "p", "n", "historyName", "v", obj("nm", "p", "t", "baja:Format", "v", "%parent.name%")),
		obj("st", "p", "n", "historyConfig", "v", obj("nm", "p", "t", "history:HistoryConfig"))}))
	types.Set("history:HistoryConfig", obj("p", "baja:Struct", "c", []any{
		obj("st", "p", "n", "id", "f", "d", "v", obj("nm", "p", "t", "baja:String", "v", ""))}))
}

// historyExt is an enabled extension holding id, its historyName set to pattern ("" keeps the default).
func historyExt(name, pattern string) *pyjson.Object {
	kids := []any{obj("nm", "p", "n", "status", "t", "baja:Status", "v", "0"),
		obj("nm", "p", "n", "enabled", "t", "baja:Boolean", "v", "true")}
	if pattern != "" {
		kids = append(kids, obj("nm", "p", "n", "historyName", "t", "baja:Format", "v", pattern))
	}
	kids = append(kids, obj("nm", "p", "n", "historyConfig", "t", "history:HistoryConfig", "s", []any{
		obj("nm", "p", "n", "id", "t", "baja:String", "v", "/FakeStation/x")}))
	return obj("nm", "p", "n", name, "t", "history:NumericIntervalHistoryExt", "s", kids)
}

// historyRig is a station with the point Pt, holding the given extensions, under /Points and an
// empty folder /Other; GetOrd answers ids.
func historyRig(t *testing.T, ids string, exts ...any) *histClient {
	t.Helper()
	pt := obj("h", "30", "t", "control:NumericPoint", "s", append([]any{
		obj("nm", "p", "n", "out", "t", "baja:StatusNumeric", "s", []any{obj("nm", "p", "n", "value", "v", "0.0")})}, exts...))
	typed := &typed{loads: loads{nodes: obj(
		pointsFolder, obj("", obj("h", "10", "t", "baja:Folder"), "Pt", obj("h", "30", "t", "control:NumericPoint")),
		pointsFolder+"/Pt", obj("", pt),
		otherFolder, obj("", obj("h", "11", "t", "baja:Folder")))}, types: fixture(t, "copy-contracts.json")}
	historyTypes(typed.types.(*pyjson.Object))
	return &histClient{typed: typed, ids: ids}
}

func copyPt(c *histClient, names ...any) (*plan.Planned, error) {
	return writeops.CopyComponent.PlanWith(c, obj("parent_ord", pointsFolder, "name", "Pt", "new_names", names), nil, histSession)
}

func replicatePt(c *histClient) (*plan.Planned, error) {
	args := obj("source_parent_ord", pointsFolder, "points", []any{"Pt"}, "targets", []any{obj("parent_ord", otherFolder)})
	return writeops.ReplicatePoints.PlanWith(c, args, budget(200), histSession)
}

func notesOf(t *testing.T, p *plan.Planned, err error) string {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	return js(t, p.Notes)
}

const arrives = "arrives disabled, with no id; nothing is recorded until it is enabled"

func TestAReplicaIntoAnotherFolderWithTheSamePointNameIsFlaggedWillCollide(t *testing.T) {
	c := historyRig(t, heldIDs, historyExt("hist", ""))
	p, err := replicatePt(c)
	notes := notesOf(t, p, err)
	for _, want := range []string{"'Pt': history extension hist " + arrives, "will_collide: /FakeStation/Pt",
		"held by the extension at slot:/Points/Pt/hist", "Duplicate history id"} {
		if !strings.Contains(notes, want) {
			t.Errorf("notes lack %q:\n%s", want, notes)
		}
	}
	if len(c.ords) != 1 {
		t.Errorf("history ids read %d times, want 1: %v", len(c.ords), c.ords)
	}
}

func TestACopyUnderTheSameParentWithANewNameIsNotFlagged(t *testing.T) {
	c := historyRig(t, heldIDs, historyExt("hist", ""))
	p, err := copyPt(c, "Pt2")
	notes := notesOf(t, p, err)
	if !strings.Contains(notes, "history extension hist "+arrives) {
		t.Errorf("notes lack the arrival rule:\n%s", notes)
	}
	if strings.Contains(notes, "will_collide") || strings.Contains(notes, "literal") {
		t.Errorf("a new point name must not be flagged:\n%s", notes)
	}
}

func TestALiteralHistoryNameIsFlaggedOnItsOwnAndCollidesOnEveryCopy(t *testing.T) {
	c := historyRig(t, heldIDs, historyExt("lit", "Fixed"))
	p, err := copyPt(c, "Pt2", "Pt3")
	notes := notesOf(t, p, err)
	if n := strings.Count(notes, "literal historyName 'Fixed'"); n != 1 {
		t.Errorf("literal flag seen %d times, want 1:\n%s", n, notes)
	}
	if n := strings.Count(notes, "will_collide: /FakeStation/Fixed"); n != 2 {
		t.Errorf("will_collide seen %d times, want 2 (one per copy):\n%s", n, notes)
	}
	if !strings.Contains(notes, "held by the extension at slot:/Points/Pt/lit") {
		t.Errorf("notes do not name the holder:\n%s", notes)
	}
}

func TestALiteralHistoryNameIsFlaggedEvenWhenTheStationHoldsNoSuchId(t *testing.T) {
	c := historyRig(t, noIds, historyExt("lit", "Fixed"))
	p, err := copyPt(c, "Pt2")
	notes := notesOf(t, p, err)
	if !strings.Contains(notes, "literal historyName 'Fixed'") || strings.Contains(notes, "will_collide") {
		t.Errorf("notes:\n%s", notes)
	}
}

func TestTheHistoryPlanSaysItCannotSeeAnOrphanedHistory(t *testing.T) {
	c := historyRig(t, noIds, historyExt("hist", ""))
	p, err := replicatePt(c)
	notes := notesOf(t, p, err)
	if !strings.Contains(notes, "orphaned history") || !strings.Contains(notes, "would adopt it") {
		t.Errorf("notes:\n%s", notes)
	}
}

func TestACopyPlanWithoutAHistoryExtensionSaysNothingNewAndReadsNoIds(t *testing.T) {
	c := historyRig(t, heldIDs)
	p, err := copyPt(c, "Pt2")
	notes := notesOf(t, p, err)
	if strings.Contains(strings.ToLower(notes), "history") || len(c.ords) != 0 {
		t.Errorf("notes %s, ids read %d times", notes, len(c.ords))
	}
	r, err := replicatePt(historyRig(t, heldIDs))
	if got := notesOf(t, r, err); strings.Contains(strings.ToLower(got), "history") {
		t.Errorf("replicate notes:\n%s", got)
	}
}

func TestTheHistoryNotesLeaveTheOpsAndTheInverseAsTheyWere(t *testing.T) {
	c := historyRig(t, heldIDs, historyExt("hist", ""))
	p, err := copyPt(c, "Pt2")
	if err != nil {
		t.Fatal(err)
	}
	op := js(t, p.Ops[0])
	if len(p.Ops) != 1 || len(p.Inverse) != 1 || strings.Contains(op, `"enabled"`) || strings.Contains(op, "/FakeStation/x") {
		t.Errorf("ops %d inverse %d: %s", len(p.Ops), len(p.Inverse), op)
	}
	if !strings.Contains(js(t, p.Notes), "historyConfig/id (d)") {
		t.Errorf("the slots left out by flag are no longer listed: %s", js(t, p.Notes))
	}
}

func TestAnUnreadableIdTableDoesNotRefuseTheCopyButSaysItWasNotChecked(t *testing.T) {
	c := historyRig(t, "", historyExt("hist", ""))
	c.idsErr = errNoServlet
	p, err := replicatePt(c)
	notes := notesOf(t, p, err)
	if !strings.Contains(notes, arrives) || !strings.Contains(notes, "was not checked") || strings.Contains(notes, "will_collide: /") {
		t.Errorf("notes:\n%s", notes)
	}
}

// A station whose enabled slot is not default-on-clone would copy the value: the plan must not
// claim the copy arrives disabled.
func TestAHistoryExtensionCopiedEnabledIsNotReportedAsDisabled(t *testing.T) {
	c := historyRig(t, heldIDs, historyExt("hist", ""))
	slots, _ := c.types.(*pyjson.Object).Get("history:HistoryExt")
	list, _ := get(slots.(*pyjson.Object), "c").([]any)
	list[1].(*pyjson.Object).Set("f", "")
	p, err := copyPt(c, "Pt2")
	notes := notesOf(t, p, err)
	if strings.Contains(notes, arrives) || !strings.Contains(notes, "the copy carries enabled=true") {
		t.Errorf("notes:\n%s", notes)
	}
}
