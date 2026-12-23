package blackbox

// n4_tag_coverage on a station whose dictionary implies tags (#1314): the dictionary flavor, and
// the equipRef of each point told apart by where it comes from (direct, implied from the device,
// implied from a tagged equip), so an equipRef that only exists because the device is implied
// equip is not counted as tagged.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// flavorDict installs a dictionary of namespace ns (type tagdictionary:TagDictionary).
func flavorDict(r *Rig, ns string) {
	svc := r.Add("2", "Services", "baja:Folder")
	tds := r.Add(svc.Handle, "TagDictionaryService", "tagdictionary:TagDictionaryService")
	d := r.Add(tds.Handle, "Dict", "tagdictionary:TagDictionary")
	r.Set(d.Handle, "namespace", map[string]any{"nm": "p", "t": "baja:String", "v": ns})
	r.Add(r.Add(d.Handle, "tagDefinitions", "tagdictionary:TagInfoList").Handle, "point", "tagdictionary:SimpleTagInfo")
}

// flavorRig has the equips Dev (implied equip, no tag) and AHU (tagged hs:equip) and the points
// ByDev, ByAhu and Direct, whose equipRef is implied from Dev, implied from AHU and a direct
// relation to AHU. withImplied false leaves every implied tag and relation out (a plain dictionary).
func flavorRig(t *testing.T, ns string, withImplied bool) *Rig {
	t.Helper()
	r, sv := servletRig(t, nil)
	flavorDict(r, ns)
	dev, ahu := r.Add("3", "Dev", "baja:Folder"), r.Add("3", "AHU", "baja:Folder")
	tcTag(r, ahu.Handle, ns+":equip")
	byDev, byAhu, direct := r.Add("3", "ByDev", "control:NumericWritable"), r.Add("3", "ByAhu", "control:NumericWritable"),
		r.Add("3", "Direct", "control:NumericWritable")
	rel := map[string]any{"nm": "p", "t": "baja:Relation", "s": []any{
		map[string]any{"nm": "p", "n": "relationId", "t": "baja:String", "v": ns + ":equipRef"},
		map[string]any{"nm": "p", "n": "sourceOrd", "t": "baja:Ord", "v": "h:" + ahu.Handle}}}
	if _, err := r.Station.AddSlot(direct.Handle, "r?", rel, "r"); err != nil {
		t.Fatal(err)
	}
	if withImplied {
		for end, c := range map[string]Component{dev.Handle: byDev, ahu.Handle: byAhu} {
			r.Station.SetImplied(c.Handle, map[string]any{ns + ":pointM": nil},
				[]map[string]any{{"rId": ns + ":equipRef", "inbound": false, "entityOrd": "local:|station:|h:" + end}})
		}
		r.Station.SetImplied(dev.Handle, map[string]any{ns + ":equipM": nil}, nil)
	}
	routeOrds(sv,
		boxstation.OrdRoute{Needle: "control:ControlPoint", Body: []byte("Slot Path\nslot:/Folder/ByDev\nslot:/Folder/ByAhu\nslot:/Folder/Direct\n")},
		boxstation.OrdRoute{Needle: "neql:hs:equip", Body: []byte("Ord\nlocal:|station:|slot:/Folder/Dev\nlocal:|station:|slot:/Folder/AHU\n")})
	return r
}

func TestTagCoverageCountsTheEquipRefOfEachPointByWhereItComesFrom(t *testing.T) {
	t.Parallel()
	r := flavorRig(t, "hs", true)
	out := r.Srv.OK("n4_tag_coverage", Args{})
	counts := out["counts"].(map[string]any)
	want := map[string]any{"direct": 1.0, "implied_from_device": 1.0, "implied_from_tagged_equip": 1.0, "implied_unclassified": 0.0, "none": 0.0}
	if !reflect.DeepEqual(counts["equip_ref"], want) {
		t.Errorf("counts.equip_ref = %v", counts["equip_ref"])
	}
	if counts["missing_equip_ref"] != 0.0 {
		t.Errorf("missing_equip_ref changed: %v", counts["missing_equip_ref"])
	}
	if note, _ := out["equip_ref_note"].(string); note == "" {
		t.Errorf("no equip_ref_note for a point whose equipRef is only the device: %v", out)
	}
}

// deviceOnlyRig has two points whose equipRef is implied from Dev, an equip nothing tags: a station
// with the hs dictionary and no tagging at all.
func deviceOnlyRig(t *testing.T, ns string) *Rig {
	t.Helper()
	r, sv := servletRig(t, nil)
	flavorDict(r, ns)
	dev := r.Add("3", "Dev", "baja:Folder")
	for _, name := range []string{"P1", "P2"} {
		p := r.Add("3", name, "control:NumericWritable")
		r.Station.SetImplied(p.Handle, map[string]any{ns + ":pointM": nil},
			[]map[string]any{{"rId": ns + ":equipRef", "inbound": false, "entityOrd": "local:|station:|h:" + dev.Handle}})
	}
	r.Station.SetImplied(dev.Handle, map[string]any{ns + ":equipM": nil}, nil)
	routeOrds(sv,
		boxstation.OrdRoute{Needle: "control:ControlPoint", Body: []byte("Slot Path\nslot:/Folder/P1\nslot:/Folder/P2\n")},
		boxstation.OrdRoute{Needle: "neql:hs:equip", Body: []byte("Ord\nlocal:|station:|slot:/Folder/Dev\n")})
	return r
}

func TestTagCoverageWithHsAndNoTaggingEveryBoundPointIsImpliedFromTheDevice(t *testing.T) {
	t.Parallel()
	out := deviceOnlyRig(t, "hs").Srv.OK("n4_tag_coverage", Args{})
	counts := out["counts"].(map[string]any)
	want := map[string]any{"direct": 0.0, "implied_from_device": 2.0, "implied_from_tagged_equip": 0.0, "implied_unclassified": 0.0, "none": 0.0}
	if !reflect.DeepEqual(counts["equip_ref"], want) {
		t.Errorf("counts.equip_ref = %v", counts["equip_ref"])
	}
	if note, _ := out["equip_ref_note"].(string); !strings.Contains(note, "nothing was tagged") {
		t.Errorf("equip_ref_note = %q", note)
	}
}

func TestTagCoverageSaysTheDictionaryFlavor(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		rig    *Rig
		flavor string
	}{"smart": {deviceOnlyRig(t, "hs"), "hs_smart"}, "plain": {flavorRig(t, "hs", false), "hs_plain"},
		"h4": {flavorRig(t, "h4", true), "h4"}, "none": {tcRig(t, false), "none"}} {
		out := c.rig.Srv.OK("n4_tag_coverage", Args{})
		if out["dictionary_flavor"] != c.flavor {
			t.Errorf("%s: dictionary_flavor = %v, want %s (flavors %v)", name, out["dictionary_flavor"], c.flavor, out["dictionary_flavors"])
		}
	}
	out := deviceOnlyRig(t, "hs").Srv.OK("n4_tag_coverage", Args{})
	found := false
	for _, f := range objects(out["dictionary_flavors"]) {
		if f["namespace"] == "hs" {
			found = f["type"] == "tagdictionary:TagDictionary" && f["name"] == "Dict" && f["flavor"] == "hs_smart"
		}
	}
	if !found {
		t.Errorf("dictionary_flavors = %v", out["dictionary_flavors"])
	}
}
