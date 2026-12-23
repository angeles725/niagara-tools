package blackbox

// n4_list_links validate (#1274): BComponent.checkLink on each existing link, in one frame.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const mismatch = "Cannot link baja:Boolean to baja:StatusNumeric"

// slotPathLink adds a link under the target b whose source is named by a slot path, as a link made
// in code with a path ORD is, and returns its name.
func slotPathLink(r *Rig, src, b Component, ss, ts string) string {
	r.T.Helper()
	var name string
	r.Station.Do(func(st *boxstation.Station) {
		name = "PathLink"
		link := &boxstation.Node{Name: name, Type: "baja:Link"}
		for _, kv := range [][2]string{{"sourceOrd", "slot:/Folder/" + src.Name}, {"sourceSlotName", ss}, {"targetSlotName", ts}} {
			link.Children = append(link.Children, &boxstation.Node{Name: kv[0], Type: "baja:String", Value: kv[1]})
		}
		target := st.ByHandle(b.Handle)
		target.Children = append(target.Children, link)
	})
	return name
}

func byLink(got []map[string]any) map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, l := range got {
		out[l["link_name"].(string)] = l
	}
	return out
}

func TestValidateReportsEachLinkTheStationRefusesWithItsReasonAndSourceKind(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	a1, a2, b := r.AddWithOut("A1", 1), r.AddWithOut("A2", 2), r.AddWithOut("B", 0)
	bad := r.Link(a1, "out", b, "in10")
	good := r.Link(a2, "out", b, "in11")
	path := slotPathLink(r, a2, b, "out", "in12")
	r.Station.RefuseLinkCheck(a1.Handle, "out", b.Handle, "in10", mismatch)
	out := r.Srv.OK("n4_list_links", Args{"ord": Folder, "validate": true})
	got := byLink(objects(out["links"]))
	if l := got[bad]; l["valid"] != false || l["reason"] != mismatch || l["source_ord_kind"] != "handle" {
		t.Errorf("refused link = %v", l)
	}
	if l := got[good]; l["valid"] != true || l["reason"] != nil || l["source_ord_kind"] != "handle" {
		t.Errorf("accepted link = %v", l)
	}
	if l := got[path]; l["valid"] != true || l["source_ord_kind"] != "slot_path" {
		t.Errorf("slot-path link = %v", l)
	}
	want := map[string]any{"checked": 3.0, "valid": 2.0, "invalid": 1.0, "not_checked": 0.0}
	if !reflect.DeepEqual(out["validation"], want) {
		t.Errorf("validation = %v, want %v", out["validation"], want)
	}
}

// A link whose source is not a handle, or a slot path of a component in the listing, cannot be
// handed to the check: valid is null and the count says so, never a guess.
func TestValidateDoesNotGuessForASourceItCannotName(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	b := r.AddWithOut("B", 0)
	r.Station.Do(func(st *boxstation.Station) {
		for i, src := range []string{"slot:/Elsewhere/X", "ord:somewhere"} {
			link := &boxstation.Node{Name: "Odd" + string(rune('A'+i)), Type: "baja:Link"}
			for _, kv := range [][2]string{{"sourceOrd", src}, {"sourceSlotName", "out"}, {"targetSlotName", "in1" + string(rune('0'+i))}} {
				link.Children = append(link.Children, &boxstation.Node{Name: kv[0], Type: "baja:String", Value: kv[1]})
			}
			st.ByHandle(b.Handle).Children = append(st.ByHandle(b.Handle).Children, link)
		}
	})
	out := r.Srv.OK("n4_list_links", Args{"ord": Folder, "validate": true})
	got := byLink(objects(out["links"]))
	for name, kind := range map[string]string{"OddA": "slot_path", "OddB": "other"} {
		l := got[name]
		if v, has := l["valid"]; !has || v != nil || l["source_ord_kind"] != kind || !strings.Contains(l["reason"].(string), "not checked") {
			t.Errorf("%s = %v", name, l)
		}
	}
	if Dig(out, "validation", "not_checked") != 2.0 || Dig(out, "validation", "checked") != 0.0 {
		t.Errorf("validation = %v", out["validation"])
	}
}

// The station may count the link being checked as the slot's "already linked": with one link into the
// slot that cannot be a second link, so the answer is shown but not called invalid.
func TestValidateDoesNotCallASingleLinkADuplicateOfItself(t *testing.T) {
	t.Parallel()
	const already = "Target property is already linked"
	r := stationRig(t)
	a1, a2, b := r.AddWithOut("A1", 1), r.AddWithOut("A2", 2), r.AddWithOut("B", 0)
	one := r.Link(a1, "out", b, "in10")
	r.Station.RefuseLinkCheck(a1.Handle, "out", b.Handle, "in10", already)
	l := objects(r.Srv.OK("n4_list_links", Args{"ord": Folder, "validate": true})["links"])[0]
	if v, has := l["valid"]; !has || v != nil || l["reason"] != already || l["link_name"] != one ||
		!strings.Contains(l["validation_note"].(string), "only link") {
		t.Errorf("single link = %v", l)
	}
	// two links into the slot: the second one is the defect, and each is refused
	r.Link(a2, "out", b, "in10")
	r.Station.RefuseLinkCheck(a2.Handle, "out", b.Handle, "in10", already)
	for _, l := range objects(r.Srv.OK("n4_list_links", Args{"ord": Folder, "validate": true})["links"]) {
		if l["valid"] != false || l["reason"] != already {
			t.Errorf("link into a shared slot = %v", l)
		}
	}
}

func TestValidateUsesOneFrameForTheWholeBatchAndNothingWithoutIt(t *testing.T) {
	t.Parallel()
	cost := func(args Args, links int) int {
		r := stationRig(t)
		b := r.AddWithOut("B", 0)
		for i := 0; i < links; i++ {
			r.Link(r.AddWithOut("A"+string(rune('a'+i)), 1), "out", b, "in"+string(rune('1'+i)))
		}
		before := r.Station.Requests()
		r.Srv.OK("n4_list_links", args)
		return r.Station.Requests() - before
	}
	plain := cost(Args{"ord": Folder}, 5)
	if with := cost(Args{"ord": Folder, "validate": true}, 5); with != plain+1 {
		t.Errorf("validate: %d requests for 5 links, want %d (one frame more)", with, plain+1)
	}
	if off := cost(Args{"ord": Folder, "validate": false}, 5); off != plain {
		t.Errorf("validate false: %d requests, want %d", off, plain)
	}
	if none := cost(Args{"ord": Folder, "validate": true}, 0); none != cost(Args{"ord": Folder}, 0) {
		t.Errorf("validate with no link made a request: %d", none)
	}
}

func TestWithoutValidateTheReplyHasNoValidationKeys(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	linkedPair(r)
	out := r.Srv.OK("n4_list_links", Args{"ord": Folder})
	if _, has := out["validation"]; has {
		t.Errorf("validation in %v", out)
	}
	for _, k := range []string{"valid", "reason", "source_ord_kind", "validation_note"} {
		if _, has := objects(out["links"])[0][k]; has {
			t.Errorf("%s in %v", k, objects(out["links"])[0])
		}
	}
}

// checkLinks answers whether the link could be added, so a healthy installed link is refused as a duplicate of
// itself (#1752). It is a real duplicate only when the listing holds the same link twice.
func TestValidateDoesNotCallAnInstalledLinkADuplicateOfItself(t *testing.T) {
	t.Parallel()
	const duplicate = "ValueError: Duplicate link already exists"
	r := stationRig(t)
	a1, a2, b := r.AddWithOut("A1", 1), r.AddWithOut("A2", 2), r.AddWithOut("B", 0)
	r.Link(a1, "out", b, "in10")
	r.Link(a2, "out", b, "in10") // another source into the same slot is not the same link
	r.Station.RefuseLinkCheck(a1.Handle, "out", b.Handle, "in10", duplicate)
	r.Station.RefuseLinkCheck(a2.Handle, "out", b.Handle, "in10", duplicate)
	out := r.Srv.OK("n4_list_links", Args{"ord": Folder, "validate": true})
	for _, l := range objects(out["links"]) {
		if v, has := l["valid"]; !has || v != nil || l["reason"] != duplicate ||
			!strings.Contains(l["validation_note"].(string), "installed") {
			t.Errorf("installed link = %v", l)
		}
	}
	if Dig(out, "validation", "invalid") != 0.0 || Dig(out, "validation", "not_checked") != 2.0 {
		t.Errorf("validation = %v", out["validation"])
	}
	r.Link(a1, "out", b, "in10") // now the same link is there twice
	invalid := 0
	for _, l := range objects(r.Srv.OK("n4_list_links", Args{"ord": Folder, "validate": true})["links"]) {
		if l["valid"] == false && l["reason"] == duplicate {
			invalid++
		}
	}
	if invalid != 2 {
		t.Errorf("%d links called duplicates, want the 2 equal ones", invalid)
	}
}
