package blackbox

// n4_list_links marks a slot with two or more incoming links (#1348).

import (
	"reflect"
	"strings"
	"testing"
)

const (
	fanInNote = "2 sources write this slot; it holds the value of the last one that changed. " +
		"After a station restart the pre-stop value is not restored: on one lab bench it was the source last in tree order."
	noFlagNote = "2 links feed this slot, which has no Fan In flag: the station refuses a second link on such a slot " +
		"through a checked link, so these links were made in code."
)

// fanIn builds two sources linked to the same slot of one target; flags is the flag set of that slot
// as the station lists it on the slot itself ("" lists none).
func fanIn(r *Rig, flags string) Component {
	a1, a2, b := r.AddWithOut("A1", 1), r.AddWithOut("A2", 2), r.AddWithOut("B", 0)
	if _, err := r.Station.AddSlot(b.Handle, "in10", StatusNumeric(0, "0"), flags); err != nil {
		r.T.Fatal(err)
	}
	r.Link(a1, "out", b, "in10")
	r.Link(a2, "out", b, "in10")
	return b
}

func fanInKeys(l map[string]any) map[string]any {
	out := map[string]any{}
	for _, k := range []string{"incoming", "fan_in_flag", "note"} {
		if v, ok := l[k]; ok {
			out[k] = v
		}
	}
	return out
}

func TestTwoLinksIntoOneSlotWithFanInAreMarked(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	fanIn(r, "f")
	got := links(r, Args{"ord": Folder})
	if len(got) != 2 {
		t.Fatalf("links = %v", got)
	}
	want := map[string]any{"incoming": 2.0, "fan_in_flag": true, "note": fanInNote}
	for _, l := range got {
		if !reflect.DeepEqual(fanInKeys(l), want) {
			t.Errorf("link %v: fan-in keys = %v, want %v", l["link_name"], fanInKeys(l), want)
		}
	}
}

func TestTwoLinksIntoOneSlotWithoutFanInSayTheyWereMadeInCode(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	fanIn(r, "")
	want := map[string]any{"incoming": 2.0, "fan_in_flag": false, "note": noFlagNote}
	for _, l := range links(r, Args{"ord": Folder}) {
		if !reflect.DeepEqual(fanInKeys(l), want) {
			t.Errorf("link %v: fan-in keys = %v, want %v", l["link_name"], fanInKeys(l), want)
		}
	}
}

// The flag the type declares counts too: the station lists a slot's own flags only when they differ.
func TestTheFanInFlagIsReadFromTheTypeContractWhenTheSlotListsNone(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	r.Station.SetRegistry(map[string]any{"kitControl:NumericConst": map[string]any{
		"c": []any{map[string]any{"st": "p", "n": "in10", "f": "f"}}}})
	b := r.AddWithOut("B", 0)
	r.Link(r.AddWithOut("A1", 1), "out", b, "in10")
	r.Link(r.AddWithOut("A2", 2), "out", b, "in10")
	for _, l := range links(r, Args{"ord": Folder}) {
		if l["fan_in_flag"] != true || l["incoming"] != 2.0 {
			t.Errorf("link %v: %v", l["link_name"], fanInKeys(l))
		}
	}
}

func TestAFlagThatCannotBeReadIsNullWithAnote(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	r.Station.SetRegistry(map[string]any{"kitControl:NumericConst": nil})
	b := r.AddWithOut("B", 0)
	r.Link(r.AddWithOut("A1", 1), "out", b, "in10")
	r.Link(r.AddWithOut("A2", 2), "out", b, "in10")
	for _, l := range links(r, Args{"ord": Folder}) {
		note, _ := l["note"].(string)
		if v, ok := l["fan_in_flag"]; !ok || v != nil || l["incoming"] != 2.0 || !strings.Contains(note, "flag was not read") {
			t.Errorf("link %v: %v", l["link_name"], fanInKeys(l))
		}
	}
}

func TestOneLinkPerSlotAddsNoKeyEvenWhenTwoSlotsOfOneTargetAreLinked(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	b := r.AddWithOut("B", 0)
	r.Link(r.AddWithOut("A1", 1), "out", b, "in10")
	r.Link(r.AddWithOut("A2", 2), "out", b, "in11")
	got := links(r, Args{"ord": Folder})
	if len(got) != 2 {
		t.Fatalf("links = %v", got)
	}
	for _, l := range got {
		if k := fanInKeys(l); len(k) != 0 {
			t.Errorf("link %v: unexpected keys %v", l["link_name"], k)
		}
	}
}

// No extra request when no slot has two links, and none for a flag the slot lists itself.
func TestFanInAddsNoRequestWhenTheSlotListsItsFlagOrNoSlotIsShared(t *testing.T) {
	t.Parallel()
	cost := func(build func(r *Rig)) int {
		r := stationRig(t)
		build(r)
		before := r.Station.Requests()
		links(r, Args{"ord": Folder})
		return r.Station.Requests() - before
	}
	single := cost(func(r *Rig) { linkedPair(r) })
	if flagged := cost(func(r *Rig) { fanIn(r, "f") }); flagged != single {
		t.Errorf("flag listed on the slot: %d requests, want %d", flagged, single)
	}
	if viaContract := cost(func(r *Rig) {
		fanIn(r, "")
	}); viaContract != single+1 {
		t.Errorf("flag from the contract: %d requests, want %d", viaContract, single+1)
	}
}
