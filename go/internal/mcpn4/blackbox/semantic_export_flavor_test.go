package blackbox

// n4_semantic_export (#1314): the namespace argument (hs or h4), a direct tag winning over an
// implied one, every value with no Haystack form listed in skipped (an infinite bound, a null unit,
// a default ORD) and the option to leave out the equip a device only implies.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// semRig serves the components Dev (implied equip), AHU (tagged equip) and P (a point with a
// direct equipRef to AHU) in namespace ns; the NEQL answer lists all three.
func semRig(t *testing.T, ns string) (*Rig, *boxstation.Servlets, map[string]Component) {
	t.Helper()
	r, sv := servletRig(t, nil)
	comps := map[string]Component{"Dev": r.Add("3", "Dev", "baja:Folder"), "AHU": r.Add("3", "AHU", "baja:Folder"),
		"P": r.Add("3", "P", "control:NumericWritable")}
	tcTag(r, comps["AHU"].Handle, ns+":equip")
	tcTag(r, comps["P"].Handle, ns+":point")
	rel := map[string]any{"nm": "p", "t": "baja:Relation", "s": []any{
		map[string]any{"nm": "p", "n": "relationId", "t": "baja:String", "v": ns + ":equipRef"},
		map[string]any{"nm": "p", "n": "sourceOrd", "t": "baja:Ord", "v": "h:" + comps["AHU"].Handle}}}
	if _, err := r.Station.AddSlot(comps["P"].Handle, "r?", rel, "r"); err != nil {
		t.Fatal(err)
	}
	r.Station.SetImplied(comps["Dev"].Handle, map[string]any{ns + ":equipM": nil}, nil)
	routeOrds(sv, boxstation.OrdRoute{Needle: "neql:", Body: []byte("Ord\nlocal:|station:|slot:/Folder/Dev\n" +
		"local:|station:|slot:/Folder/AHU\nlocal:|station:|slot:/Folder/P\n")})
	return r, sv, comps
}

func gridRows(out map[string]any) []map[string]any { return objects(Dig(out, "grid", "rows")) }

func TestSemanticExportNamespaceH4ExportsAnH4OnlyStation(t *testing.T) {
	t.Parallel()
	r, sv, _ := semRig(t, "h4")
	if rows := gridRows(r.Srv.OK("n4_semantic_export", Args{})); len(rows) != 3 || rows[0]["equip"] != nil || rows[1]["equip"] != nil {
		t.Errorf("hs export of an h4 station: %v", rows)
	}
	out := r.Srv.OK("n4_semantic_export", Args{"namespace": "h4"})
	rows := gridRows(out)
	if len(rows) != 3 || out["namespace"] != "h4" || rows[1]["equip"] == nil || rows[2]["point"] == nil ||
		!reflect.DeepEqual(rows[2]["equipRef"], map[string]any{"_kind": "ref", "val": "Folder.AHU"}) {
		t.Errorf("rows = %v", rows)
	}
	if reqs := ordRequests(sv); !strings.Contains(reqs[len(reqs)-1], "neql:h4:site or h4:space or h4:equip or h4:point") {
		t.Errorf("the default query of namespace h4 = %q", reqs[len(reqs)-1])
	}
}

func TestSemanticExportWithoutNewArgumentsIsTheHsExport(t *testing.T) {
	t.Parallel()
	r, sv, _ := semRig(t, "hs")
	out := r.Srv.OK("n4_semantic_export", Args{})
	if rows := gridRows(out); len(rows) != 3 || rows[1]["equip"] == nil {
		t.Errorf("rows = %v", rows)
	}
	for _, k := range []string{"namespace", "omitted"} {
		if _, has := out[k]; has && k == "omitted" {
			t.Errorf("%s present without its option: %v", k, out[k])
		}
	}
	if reqs := ordRequests(sv); !strings.Contains(reqs[0], "neql:hs:site or hs:space or hs:equip or hs:point") {
		t.Errorf("query = %q", reqs[0])
	}
}

func TestSemanticExportADirectTagWinsOverAnImpliedOne(t *testing.T) {
	t.Parallel()
	r, _, c := semRig(t, "hs")
	d := map[string]any{"nm": "p", "t": "baja:String", "v": "Direct name"}
	if _, err := r.Station.AddSlot(c["P"].Handle, "hs$3adis", d, "m"); err != nil {
		t.Fatal(err)
	}
	r.Station.SetImplied(c["P"].Handle, map[string]any{"hs:disS": "Implied name", "hs:kindS": "Number"}, nil)
	row := gridRows(r.Srv.OK("n4_semantic_export", Args{}))[2]
	if row["dis"] != "Direct name" || row["kind"] != "Number" {
		t.Errorf("row = %v (a direct hs:dis must win, an implied hs:kind is still exported)", row)
	}
}

func TestSemanticExportListsEveryValueWithNoHaystackFormInSkipped(t *testing.T) {
	t.Parallel()
	r, _, c := semRig(t, "hs")
	for name, v := range map[string]string{"hs$3adirectMax": "Infinity", "hs$3adirectMin": "-inf"} {
		if _, err := r.Station.AddSlot(c["P"].Handle, name, map[string]any{"nm": "p", "t": "baja:Double", "v": v}, "m"); err != nil {
			t.Fatal(err)
		}
	}
	r.Station.SetImplied(c["P"].Handle, map[string]any{"hs:minValN": "dnInf", "hs:maxValN": "dpInf", "hs:nanN": "dNaN",
		"hs:unitU": "null", "hs:ordO": "null", "hs:okD": "1.5"}, nil)
	out := r.Srv.OK("n4_semantic_export", Args{})
	row := gridRows(out)[2]
	for k, v := range row {
		if s, _ := Dig(map[string]any{"v": v}, "v", "val").(float64); s != 0 && (s > 1e300 || s < -1e300) {
			t.Errorf("%s = %v is infinite", k, v)
		}
	}
	why := map[string]string{}
	for _, s := range objects(out["skipped"]) {
		why[s["tag"].(string)] = s["why"].(string)
	}
	for tag, want := range map[string]string{"hs:directMax": "not finite", "hs:directMin": "not finite", "hs:minVal": "not finite",
		"hs:maxVal": "not finite", "hs:nan": "not finite", "hs:unit": "null unit", "hs:ord": "default ORD"} {
		if !strings.Contains(why[tag], want) {
			t.Errorf("skipped %s = %q, want it to say %q (all: %v)", tag, why[tag], want, why)
		}
	}
	if row["ok"] == nil {
		t.Errorf("a finite implied value was dropped: %v", row)
	}
}

func TestSemanticExportCanLeaveOutTheEquipADeviceOnlyImplies(t *testing.T) {
	t.Parallel()
	r, _, _ := semRig(t, "hs")
	out := r.Srv.OK("n4_semantic_export", Args{"exclude_device_equip": true})
	rows := gridRows(out)
	if len(rows) != 2 || rows[0]["dis"] != "AHU" || rows[1]["dis"] != "P" || out["entities"] != 2.0 {
		t.Fatalf("rows = %v", rows)
	}
	omitted, _ := out["omitted"].(map[string]any)
	if omitted["device_equip"] != 1.0 || omitted["relations"] != 0.0 {
		t.Errorf("omitted = %v", out["omitted"])
	}
}
