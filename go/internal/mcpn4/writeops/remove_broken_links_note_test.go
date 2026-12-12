package writeops_test

// Issue #1344: n4_remove_component's plan says what the removal does to the target slot of each
// broken link, and warns when another link into that slot survives. The refusal rule, the token
// and the inverse (so n4_rollback) do not change.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

const (
	bnSentence = "the target slot returns to its declared default when its link is removed; a link that stays " +
		"does not write it again until its own source changes"
	bnQ = esFolder + "/Q"
	bnR = esFolder + "/R"
)

// bnStation is the echo station with a second source R (h 8) linked into Q.in10, a Fan In slot
// (flags "f"), beside Q.Link (P.x -> in10). Q.in11 (P.out) has no other link.
func bnStation(fanIn, second bool) *echoStation {
	s := newEchoStation()
	folder := s.trees[esFolder]
	rNamed := obj("nm", "p", "n", "R", "h", "8", "t", "control:NumericWritable")
	flags := "f"
	if !fanIn {
		flags = ""
	}
	in10 := esNode("in10", "baja:Double", "v", "0.0")
	if flags != "" {
		in10.Set("f", flags)
	}
	kids := get(folder, "s").([]any)
	q := kids[1].(*pyjson.Object)
	extra := []any{in10}
	if second {
		extra = append(extra, esLink("Link2", "8", "out", "in10"))
	}
	for i, l := range append(get(q, "s").([]any), extra...) {
		if lo := l.(*pyjson.Object); isBaja(lo, "baja:Link") {
			lo.Set("h", "2"+string(rune('0'+i)))
			s.trees[bnQ+"/"+get(lo, "n").(string)] = lo
		}
	}
	q.Set("s", append(get(q, "s").([]any), extra...))
	folder.Set("s", append(kids, rNamed))
	s.trees[bnQ] = q
	s.trees[bnR] = rNamed
	return s
}

func bnPlan(t *testing.T, s *echoStation, parent, name string, extra ...any) (*plan.Planned, error) {
	t.Helper()
	p, err := planOn(t, s, parent, name, extra...)
	return p, err
}

func bnNotes(t *testing.T, p *plan.Planned) string { return esJSON(t, p.Notes) }

func TestBrokenLinkWithNoOtherLinkGetsTheFixedSentenceAndAnEmptyList(t *testing.T) {
	p, err := bnPlan(t, bnStation(false, false), esP, "x", "acknowledge_links", true)
	if err != nil {
		t.Fatal(err)
	}
	links := get(p.Keys, "outgoing_links_broken").([]any)
	if len(links) != 1 {
		t.Fatalf("links = %s", esJSON(t, links))
	}
	e := links[0].(*pyjson.Object)
	if get(e, "target_slot") != "in10" || esJSON(t, get(e, "other_links_into_slot")) != "[]" ||
		get(e, "target_slot_flags_fan_in") != false {
		t.Errorf("entry = %s", esJSON(t, e))
	}
	if notes := bnNotes(t, p); !strings.Contains(notes, bnSentence) || strings.Contains(notes, "WARN") {
		t.Errorf("notes = %s", notes)
	}
}

func TestBrokenLinkIntoAFanInSlotWithASecondLinkWarnsNamingTheSurvivingSource(t *testing.T) {
	p, err := bnPlan(t, bnStation(true, true), esP, "x", "acknowledge_links", true)
	if err != nil {
		t.Fatal(err)
	}
	e := get(p.Keys, "outgoing_links_broken").([]any)[0].(*pyjson.Object)
	if get(e, "target_slot_flags_fan_in") != true {
		t.Errorf("fan-in flag not set: %s", esJSON(t, e))
	}
	want := `[{"link": "Link2", "source": "station:|slot:/Folder/R", "source_slot": "out"}]`
	if got := esJSON(t, get(e, "other_links_into_slot")); got != want {
		t.Errorf("other_links_into_slot = %s, want %s", got, want)
	}
	notes := bnNotes(t, p)
	for _, w := range []string{"WARN", "station:|slot:/Folder/R/out", bnSentence} {
		if !strings.Contains(notes, w) {
			t.Errorf("notes lack %q: %s", w, notes)
		}
	}
}

// The refusal rule is unchanged (still refuses without acknowledge_links), and its text carries
// the fact and the sentence.
func TestRefusalNamesTheSurvivingSourceAndStillRefuses(t *testing.T) {
	_, err := bnPlan(t, bnStation(true, true), esP, "x")
	if err == nil {
		t.Fatal("planned without acknowledge_links")
	}
	msg := err.Error()
	for _, w := range []string{"in10 <- x", "acknowledge_links", "WARN", "station:|slot:/Folder/R/out", bnSentence} {
		if !strings.Contains(msg, w) {
			t.Errorf("refusal lacks %q: %s", w, msg)
		}
	}
}

// Removing a link component: its parent is the target; the same sentence, a WARN for the links that stay.
func TestRemovingALinkComponentSaysWhatHappensToItsTargetSlot(t *testing.T) {
	p, err := bnPlan(t, bnStation(true, true), bnQ, "Link")
	if err != nil {
		t.Fatal(err)
	}
	notes := bnNotes(t, p)
	// R is outside the two levels loaded under Q, so its source stays the handle ORD the link stores.
	for _, w := range []string{"WARN", "Link2 <- h:8/out", bnSentence} {
		if !strings.Contains(notes, w) {
			t.Errorf("notes lack %q: %s", w, notes)
		}
	}
	// The only link into in11 (Link1): the sentence without a WARN.
	p, err = bnPlan(t, bnStation(true, true), bnQ, "Link1")
	if err != nil {
		t.Fatal(err)
	}
	if notes := bnNotes(t, p); !strings.Contains(notes, bnSentence) || strings.Contains(notes, "WARN") {
		t.Errorf("notes = %s", notes)
	}
}

// No outgoing link: the reply carries neither the sentence nor the fields.
func TestRemoveWithNoOutgoingLinkIsUnchanged(t *testing.T) {
	p, err := bnPlan(t, bnStation(true, true), esP, "tst$3acap")
	if err != nil {
		t.Fatal(err)
	}
	if notes := bnNotes(t, p); strings.Contains(notes, "declared default") || strings.Contains(notes, "WARN") {
		t.Errorf("notes = %s", notes)
	}
	if _, ok := p.Keys.Get("outgoing_links_broken"); ok {
		t.Errorf("keys = %s", esJSON(t, p.Keys))
	}
}

// compact carries the new fields in plan.inverse_summary and leaves plan_hash alone; the inverse
// (n4_rollback's input) holds no new field.
func TestCompactSummaryCarriesTheFieldsWithoutChangingThePlanHash(t *testing.T) {
	full, err := bnPlan(t, bnStation(true, true), esP, "x", "acknowledge_links", true)
	if err != nil {
		t.Fatal(err)
	}
	compact, err := bnPlan(t, bnStation(true, true), esP, "x", "acknowledge_links", true, "compact", true)
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]any{"outgoing_links": 1, "outgoing_links_fan_in": 1, "outgoing_links_with_other_links": 1} {
		if got := get(compact.Summary, k); got != want {
			t.Errorf("summary %s = %v, want %v: %s", k, got, want, esJSON(t, compact.Summary))
		}
	}
	sess := &session.Session{StationName: "FakeStation"}
	_, h1, _ := plan.Hashed("n4_remove_component", full, sess)
	_, h2, _ := plan.Hashed("n4_remove_component", compact, sess)
	if h1 != h2 {
		t.Errorf("compact plan_hash %s differs from the full run's %s", h2, h1)
	}
	inv := esJSON(t, full.Inverse)
	if strings.Contains(inv, "other_links_into_slot") || strings.Contains(inv, "fan_in") {
		t.Errorf("the inverse carries the new fields: %s", inv)
	}
	want := `"outgoing_link": {"target": "station:|slot:/Folder/Q", "target_slot": "in10", "source_path": "", ` +
		`"source_slot": "x", "target_h": "7"}`
	if !strings.Contains(inv, want) {
		t.Errorf("inverse changed: %s", inv)
	}
}

func planOn(t *testing.T, s *echoStation, parent, name string, extra ...any) (*plan.Planned, error) {
	t.Helper()
	return esPlanOn(t, s, parent, name, extra...)
}

var _ = writeops.RemoveComponent

func isBaja(o *pyjson.Object, t string) bool { return get(o, "t") == t }
