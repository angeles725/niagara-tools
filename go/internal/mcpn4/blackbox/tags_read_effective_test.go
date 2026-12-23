package blackbox

// n4_read_tags effective (#1312): per tag id the tag a query sees, with its source, and the implied
// value a direct tag hides. The direct tag wins (SmartTagSet.java:108-111); the two sets themselves
// stay as they are.

import (
	"reflect"
	"testing"
)

// effectivePoint is a point with a direct hs:unit (a String) and a direct tst:label, and implied
// hs:unit (a Unit, the facet's), hs:point and n:name.
func effectivePoint(t *testing.T, r *Rig) Component {
	t.Helper()
	c := r.Add("3", "Pt", "")
	for name, body := range map[string]map[string]any{
		"hs$3aunit":   {"nm": "p", "t": "baja:String", "v": "kW"},
		"tst$3alabel": {"nm": "p", "t": "baja:String", "v": "hello"},
	} {
		if _, err := r.Station.AddSlot(c.Handle, name, body, "m"); err != nil {
			t.Fatal(err)
		}
	}
	r.Station.SetImplied(c.Handle, map[string]any{"hs:unitU": "celsius", "hs:pointM": nil, "n:nameS": "Pt"}, nil)
	return c
}

func effectiveOf(t *testing.T, r *Rig, args Args) []map[string]any {
	t.Helper()
	args["effective"] = true
	return objects(objects(r.Srv.OK("n4_read_tags", args)["components"])[0]["effective"])
}

func TestReadTagsEffectiveGivesTheDirectTagAndTheImpliedValueItHides(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	effectivePoint(t, r)
	got := map[string]map[string]any{}
	for _, e := range effectiveOf(t, r, Args{"ord": Folder + "/Pt"}) {
		if _, dup := got[e["id"].(string)]; dup {
			t.Errorf("%v appears twice", e["id"])
		}
		got[e["id"].(string)] = e
	}
	unit := got["hs:unit"]
	if !reflect.DeepEqual(unit["effective"], map[string]any{"value": "kW", "source": "direct"}) || unit["shadowed_implied"] != "celsius" {
		t.Errorf("hs:unit = %v", unit)
	}
	if !reflect.DeepEqual(got["hs:point"]["effective"], map[string]any{"value": nil, "source": "implied"}) {
		t.Errorf("hs:point = %v", got["hs:point"])
	}
	if _, has := got["hs:point"]["shadowed_implied"]; has {
		t.Errorf("a tag nothing hides has shadowed_implied: %v", got["hs:point"])
	}
	if !reflect.DeepEqual(got["tst:label"]["effective"], map[string]any{"value": "hello", "source": "direct"}) ||
		!reflect.DeepEqual(got["n:name"]["effective"], map[string]any{"value": "Pt", "source": "implied"}) {
		t.Errorf("label %v, name %v", got["tst:label"], got["n:name"])
	}
	if _, has := got["hs:siteRef"]; has || len(got) != 4 {
		t.Errorf("effective has %d ids: %v", len(got), got)
	}
}

func TestReadTagsEffectiveOfAPointWithNoTagsHasNoEntry(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	r.Add("3", "Bare", "")
	if got := effectiveOf(t, r, Args{"ord": Folder + "/Bare"}); len(got) != 0 {
		t.Errorf("effective = %v", got)
	}
}

func TestReadTagsWithoutEffectiveIsTheSameReplyAndEffectiveOnlyAddsItsField(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	effectivePoint(t, r)
	plain := objects(r.Srv.OK("n4_read_tags", Args{"ord": Folder + "/Pt", "relations": "all"})["components"])[0]
	if _, has := plain["effective"]; has {
		t.Errorf("a call without effective carries it: %v", plain["effective"])
	}
	with := objects(r.Srv.OK("n4_read_tags", Args{"ord": Folder + "/Pt", "relations": "all", "effective": true})["components"])[0]
	delete(with, "effective")
	if !reflect.DeepEqual(plain, with) {
		t.Errorf("effective changed the existing fields:\n%v\n%v", plain, with)
	}
}

func TestReadTagsEffectiveWithoutImpliedHoldsTheDirectTagsAndSaysSo(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	effectivePoint(t, r)
	comp := objects(r.Srv.OK("n4_read_tags", Args{"ord": Folder + "/Pt", "implied": false, "effective": true})["components"])[0]
	list := objects(comp["effective"])
	if len(list) != 2 || list[0]["shadowed_implied"] != nil || comp["effective_note"] == nil {
		t.Errorf("effective = %v, note %v", comp["effective"], comp["effective_note"])
	}
}
