package blackbox

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// boundGolden is a golden whose Double config "code" is bound to slot of the component at target; frozen
// gives Part the frozen child ext, which a load returns with no type.
func boundGolden(t *testing.T, partType string, registry map[string]any, frozen bool, slot string) *Rig {
	t.Helper()
	r := verifiedRig(t)
	registry["baja:Component"] = map[string]any{}
	r.Station.SetRegistry(registry)
	g := r.Add("3", "Golden", "baja:Component")
	part := r.Add(g.Handle, "Part", "baja:Component").Handle
	target := part
	if frozen {
		target = r.Add(part, "ext", "baja:Component").Handle
	}
	cfg := r.Add(g.Handle, "templateConfig", "template:TemplateConfig").Handle
	r.Set(cfg, "code", map[string]any{"nm": "p", "t": "baja:Double", "v": "1.0"})
	r.Station.Do(func(st *boxstation.Station) {
		st.ByHandle(part).Type = partType
		if frozen {
			st.ByHandle(target).Type = ""
		}
	})
	rvBind(r, cfg, "bind_code", "code", "h:"+target, slot)
	return r
}

func boundConfigIsPlain(t *testing.T, r *Rig) {
	t.Helper()
	if res := r.Srv.Call("n4_set_slot", Args{"ord": Folder + "/Golden/templateConfig", "slot": "code",
		"value": 5.0, "value_type": "baja:Double"}); res.IsError {
		t.Errorf("set_slot: %s", res.Text)
	}
	got := jsonText(r.Srv.Dry("n4_copy_component", Args{"parent_ord": Folder, "name": "Golden", "new_names": []any{"G2"}}))
	if strings.Contains(got, "holding a secret") {
		t.Errorf("copy leaves the config out: %s", got)
	}
}

func extRegistry(slotType string) map[string]any {
	return map[string]any{
		"kitBench:Dev": map[string]any{"p": "baja:Component", "c": []any{
			dfxProp("ext", map[string]any{"nm": "p", "t": "kitBench:Ext", "d": "ext", "v": ""})}},
		"kitBench:Ext": map[string]any{"p": "baja:Component", "c": []any{
			dfxProp("level", map[string]any{"nm": "p", "t": slotType, "v": "0.0"})}}}
}

// A load leaves out the type of a frozen child: the type above it declares it.
func TestAConfigBoundToASlotOfAFrozenChildStaysPlain(t *testing.T) {
	boundConfigIsPlain(t, boundGolden(t, "kitBench:Dev", extRegistry("baja:Double"), true, "level"))
}

func TestAConfigBoundToAPasswordOfAFrozenChildIsRefused(t *testing.T) {
	r := boundGolden(t, "kitBench:Dev", extRegistry("baja:Password"), true, "level")
	if res := r.Srv.Call("n4_set_slot", Args{"ord": Folder + "/Golden/templateConfig", "slot": "code",
		"value": 5.0, "value_type": "baja:Double"}); !res.IsError {
		t.Errorf("accepted: %s", res.Text)
	}
}

// A station may describe a Status struct with no fields.
func TestAConfigBoundToAStatusValueStaysPlain(t *testing.T) {
	boundConfigIsPlain(t, boundGolden(t, "control:NumericWritable", map[string]any{
		"control:NumericWritable": map[string]any{"p": "baja:Component", "c": []any{
			dfxProp("fallback", map[string]any{"nm": "p", "t": "baja:StatusNumeric"})}},
		"baja:StatusNumeric": map[string]any{}}, false, "fallback/value"))
}

// The same for a deploy: a template file names the frozen child with no type.
func TestDeploySetsASlotOfAFrozenChild(t *testing.T) {
	path := filepath.Join(t.TempDir(), "FanCoil.ntpl")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := zip.NewWriter(f)
	for _, name := range []string{"template-manifest.xml", "template.bog"} {
		data, err := os.ReadFile(filepath.Join("..", "writeops", "testdata", "template", "FanCoil", name))
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if name == "template.bog" {
			loc := "<p n=\"targetOrd\" t=\"b:Ord\" v=\"h:2\"/>\n    <p n=\"sourceSlot\" v=\"Location\"/>"
			if !strings.Contains(text, loc) {
				t.Fatal("binding text not found")
			}
			text = strings.Replace(text, loc, strings.Replace(loc, "h:2", "h:30", 1), 1)
			at := strings.Index(text, `<p n="sourceSlot" v="Location"/>`)
			text = text[:at] + strings.Replace(text[at:], `v="location"`, `v="level"`, 1)
			text = strings.Replace(text, `<p n="FanAuto" t="b:Boolean" v="true"/>`, "", 1)
			text = strings.Replace(text, `<p n="ntpl$3atitle"`,
				"<p n=\"Dev\" h=\"31\" m=\"k=kitBench\" t=\"k:Dev\"><p n=\"ext\" h=\"30\"><p n=\"level\" v=\"old\"/></p></p>\n  <p n=\"ntpl$3atitle\"", 1)
		}
		e, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	d := destructiveRig(t, nil)
	d.withContractsOf(extRegistry("baja:String"))
	if res := d.Srv.Call("n4_deploy_template", Args{"template_file": path, "parent_ord": Folder, "name": "FC1",
		"settings": map[string]any{"Location": "Room-9"}}); res.IsError {
		t.Errorf("deploy: %s", res.Text)
	}
}
