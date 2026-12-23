package blackbox

// n4_relation_explain (#1313): why a point has no implied equipRef or siteRef, from a closed list of
// causes, each with the path of the component the search stopped at. Read-only.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	reEquipRef = "hs:equipRef"
	reSiteRef  = "hs:siteRef"
	reNoServe  = "station:|slot:/Services/TagDictionaryService"
)

// reDictionaries gives the station a TagDictionaryService (status bits given) holding one
// dictionary per namespace.
func reDictionaries(r *Rig, status string, namespaces ...string) {
	svc := r.Add("2", "Services", "baja:Folder")
	tds := r.Add(svc.Handle, "TagDictionaryService", "tagdictionary:TagDictionaryService")
	if status != "" {
		r.Set(tds.Handle, "status", map[string]any{"nm": "p", "t": "baja:Status", "v": status})
		r.Set(tds.Handle, "faultCause", map[string]any{"nm": "p", "t": "baja:String", "v": "licence limit"})
	}
	for _, ns := range namespaces {
		d := r.Add(tds.Handle, "Dict"+ns, "tagdictionary:TagDictionary")
		r.Set(d.Handle, "namespace", map[string]any{"nm": "p", "t": "baja:String", "v": ns})
	}
}

// reTag gives the component with handle h the direct marker tag id (hs:equip is the slot hs$3aequip).
func reTag(r *Rig, h, id string) {
	r.T.Helper()
	slot := strings.Replace(id, ":", "$3a", 1)
	if _, err := r.Station.AddSlot(h, slot, map[string]any{"nm": "p", "t": "baja:Marker", "v": "M"}, "m"); err != nil {
		r.T.Fatal(err)
	}
}

// rePoint adds a control point named name under the component with handle parent. A point bound to
// a device has a proxyExt of type proxy; one with no proxy ("") is a logic point, whose proxyExt is
// at its declared default (NullProxyExt), so a load leaves it out.
func rePoint(r *Rig, parent, name, proxy string) Component {
	p := r.Add(parent, name, "control:NumericWritable")
	if proxy != "" {
		r.Station.Do(func(st *boxstation.Station) { st.Component(st.ByHandle(p.Handle), "proxyExt", proxy, "") })
	}
	return p
}

func reImplied(r *Rig, point Component, rel, endHandle string) {
	r.Station.SetImplied(point.Handle, map[string]any{"hs:pointM": nil},
		[]map[string]any{{"rId": rel, "inbound": false, "entityOrd": "local:|station:|h:" + endHandle}})
}

func reExplain(r *Rig, point, rel string) map[string]any {
	r.T.Helper()
	return r.Srv.OK("n4_relation_explain", Args{"point": point, "relation": rel})
}

func reWant(t *testing.T, out map[string]any, status, cause, stoppedAt string) {
	t.Helper()
	if out["status"] != status || out["cause"] != cause || out["stopped_at"] != stoppedAt {
		t.Errorf("status %v cause %v stopped_at %v, want %s %s %s\n%v", out["status"], out["cause"], out["stopped_at"],
			status, cause, stoppedAt, out)
	}
	if text, _ := out["explanation"].(string); status == "absent" && text == "" {
		t.Errorf("an absent relation carries no explanation: %v", out)
	}
}

func TestRelationExplainAnswersNullProxyExtForALogicPointOnATaggedEquip(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	reDictionaries(r, "", "hs")
	equip := r.Add("3", "Ahu", "baja:Folder")
	reTag(r, equip.Handle, "hs:equip")
	p := rePoint(r, equip.Handle, "Logic", "")
	r.Station.SetImplied(p.Handle, map[string]any{"hs:pointM": nil}, nil)
	reWant(t, reExplain(r, Folder+"/Ahu/Logic", reEquipRef), "absent", "null_proxy_ext", Folder+"/Ahu/Logic/proxyExt")
}

func TestRelationExplainAnswersImpliedFromDeviceForABoundPointUnderADeviceWithHs(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	reDictionaries(r, "", "hs")
	dev := r.Add("3", "Dev", "baja:Folder")
	r.Station.SetImplied(dev.Handle, map[string]any{"hs:equipM": nil}, nil)
	p := rePoint(r, dev.Handle, "Temp", "bacnet:BacnetProxyExt")
	reImplied(r, p, reEquipRef, dev.Handle)
	out := reExplain(r, Folder+"/Dev/Temp", reEquipRef)
	if out["status"] != "present" || out["source"] != "implied_from_device" || out["endpoint_ord"] != "local:|station:|h:"+dev.Handle {
		t.Errorf("reply = %v", out)
	}
	if out["endpoint"] != Folder+"/Dev" {
		t.Errorf("endpoint = %v", out["endpoint"])
	}
}

func TestRelationExplainSaysImpliedFromTaggedEquipAndDirectWhenTheRelationIsThere(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	reDictionaries(r, "", "hs")
	ahu := r.Add("3", "Ahu", "baja:Folder")
	reTag(r, ahu.Handle, "hs:equip")
	p := rePoint(r, ahu.Handle, "Temp", "bacnet:BacnetProxyExt")
	reImplied(r, p, reEquipRef, ahu.Handle)
	if out := reExplain(r, Folder+"/Ahu/Temp", reEquipRef); out["status"] != "present" || out["source"] != "implied_from_tagged_equip" {
		t.Errorf("tagged: %v", out)
	}
	d := rePoint(r, "3", "Direct", "")
	rel := map[string]any{"nm": "p", "t": "baja:Relation", "s": []any{
		map[string]any{"nm": "p", "n": "relationId", "t": "baja:String", "v": reEquipRef},
		map[string]any{"nm": "p", "n": "sourceOrd", "t": "baja:Ord", "v": "slot:/Folder/Ahu"}}}
	if _, err := r.Station.AddSlot(d.Handle, "r?", rel, "r"); err != nil {
		t.Fatal(err)
	}
	if out := reExplain(r, Folder+"/Direct", reEquipRef); out["status"] != "present" || out["source"] != "direct" ||
		out["endpoint_ord"] != "slot:/Folder/Ahu" {
		t.Errorf("direct: %v", out)
	}
}

func TestRelationExplainSaysTheDictionaryHasNoSmartRelationWithH4(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	reDictionaries(r, "", "h4")
	dev := r.Add("3", "Dev", "baja:Folder")
	rePoint(r, dev.Handle, "Temp", "bacnet:BacnetProxyExt")
	reWant(t, reExplain(r, Folder+"/Dev/Temp", reEquipRef), "absent", "dictionary_has_no_smart_relation", reNoServe)
}

func TestRelationExplainSaysADirectRelationOfTheIdHidesTheImpliedSearch(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	reDictionaries(r, "", "hs")
	p := rePoint(r, "3", "Temp", "bacnet:BacnetProxyExt")
	rel := map[string]any{"nm": "p", "t": "baja:Relation", "s": []any{
		map[string]any{"nm": "p", "n": "relationId", "t": "baja:String", "v": reEquipRef},
		map[string]any{"nm": "p", "n": "inbound", "t": "baja:Boolean", "v": "true"},
		map[string]any{"nm": "p", "n": "sourceOrd", "t": "baja:Ord", "v": "slot:/Folder"}}}
	if _, err := r.Station.AddSlot(p.Handle, "r?", rel, "r"); err != nil {
		t.Fatal(err)
	}
	reWant(t, reExplain(r, Folder+"/Temp", reEquipRef), "absent", "direct_relation_by_id", Folder+"/Temp/r")
}

func TestRelationExplainSaysNoAncestorHasTheEquipTag(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	reDictionaries(r, "", "hs")
	g := r.Add("3", "Group", "baja:Folder")
	rePoint(r, g.Handle, "Temp", "bacnet:BacnetProxyExt")
	out := reExplain(r, Folder+"/Group/Temp", reEquipRef)
	reWant(t, out, "absent", "no_ancestor_with_equip_tag", "station:|slot:/")
	if steps, _ := out["checked"].([]any); len(steps) < 3 {
		t.Errorf("checked = %v", out["checked"])
	}
}

func TestRelationExplainSaysTheEquipHasNoSiteRef(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	reDictionaries(r, "", "hs")
	ahu := r.Add("3", "Ahu", "baja:Folder")
	reTag(r, ahu.Handle, "hs:equip")
	rePoint(r, ahu.Handle, "Temp", "bacnet:BacnetProxyExt")
	reWant(t, reExplain(r, Folder+"/Ahu/Temp", reSiteRef), "absent", "equip_without_site_ref", Folder+"/Ahu")
}

func TestRelationExplainSaysTheServiceIsInFault(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	reDictionaries(r, "2", "hs")
	rePoint(r, "3", "Temp", "bacnet:BacnetProxyExt")
	out := reExplain(r, Folder+"/Temp", reEquipRef)
	reWant(t, out, "absent", "service_off_or_fault", reNoServe)
	if text, _ := out["explanation"].(string); !strings.Contains(text, "licence limit") || !strings.Contains(text, "fault") {
		t.Errorf("explanation = %q", text)
	}
}

func TestRelationExplainNamesAnUnexplainedAbsenceAndNeverGuesses(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	reDictionaries(r, "", "hs")
	ahu := r.Add("3", "Ahu", "baja:Folder")
	reTag(r, ahu.Handle, "hs:equip")
	rePoint(r, ahu.Handle, "Temp", "bacnet:BacnetProxyExt")
	out := reExplain(r, Folder+"/Ahu/Temp", reEquipRef)
	if out["status"] != "absent" || out["cause"] != "undetermined" {
		t.Errorf("reply = %v", out)
	}
}

// reDeep is a rig with a chain of levels folders under the Folder and a bound point at its end; it
// returns the point's ORD.
func reDeep(t *testing.T, levels int) (*Rig, string) {
	r := stationRig(t)
	reDictionaries(r, "", "hs")
	parent, ord := "3", Folder
	for i := 0; i < levels; i++ {
		name := "L" + strings.Repeat("x", i%3) + string(rune('a'+i%26)) + string(rune('a'+i/26))
		parent, ord = r.Add(parent, name, "baja:Folder").Handle, ord+"/"+name
	}
	rePoint(r, parent, "Temp", "bacnet:BacnetProxyExt")
	return r, ord + "/Temp"
}

func TestRelationExplainIsReadOnlyAndBoundsTheAncestorWalk(t *testing.T) {
	t.Parallel()
	counts := []int{}
	for _, levels := range []int{20, 30} {
		r, point := reDeep(t, levels)
		before := r.Station.Requests()
		out := reExplain(r, point, reEquipRef)
		counts = append(counts, r.Station.Requests()-before)
		if out["cause"] != "undetermined" || !strings.Contains(out["explanation"].(string), "walk was cut") {
			t.Errorf("a cut walk is not a cause: %v", out)
		}
		for _, key := range []string{"confirmation_token", "plan", "batch_id"} {
			if _, has := out[key]; has {
				t.Errorf("a read carries %s", key)
			}
		}
		if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
			t.Errorf("journal = %v", lines)
		}
	}
	if counts[0] != counts[1] {
		t.Errorf("the requests grow with the depth: %v", counts)
	}
}

func TestRelationExplainRefusesAnORDThatIsNotAStationORDAndAnUnknownRelation(t *testing.T) {
	t.Parallel()
	r := stationRig(t)
	if msg := r.Srv.Err("n4_relation_explain", Args{"point": "slot:/Folder/X", "relation": reEquipRef}); !strings.Contains(msg, "station ORD") {
		t.Errorf("point refusal = %q", msg)
	}
	if code := r.Srv.CallError("n4_relation_explain", Args{"point": Folder + "/X", "relation": "hs:nope"}); code != -32602 {
		t.Errorf("an unknown relation answered code %d, want -32602 (schema refusal)", code)
	}
	if msg := r.Srv.Err("n4_relation_explain", Args{"point": Folder + "/X", "relation": "equipRef"}); msg == "" {
		t.Errorf("a missing component is an error with its text")
	}
}
