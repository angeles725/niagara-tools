package blackbox

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A setting bound to an inner templateConfig slot that is bound to a Password.
func TestDeployThroughAChainIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "FanCoil.ntpl")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	inner := `<p n="Inner" h="20" t="b:Folder">
   <p n="door" t="b:Password" v=""/>
   <p n="templateConfig" h="21" m="ntp=template" t="ntp:TemplateConfig">
    <p n="mid" t="b:String" v=""/>
    <p n="ConfigBinding" f="h" t="ntp:ConfigBinding">
     <p n="targetOrd" t="b:Ord" v="h:20"/>
     <p n="sourceSlot" v="mid"/>
     <p n="targetSlot" v="door"/>
    </p>
   </p>
  </p>
  <p n="ntpl$3atitle"`
	loc := "<p n=\"targetOrd\" t=\"b:Ord\" v=\"h:2\"/>\n    <p n=\"sourceSlot\" v=\"Location\"/>\n    <p n=\"targetSlot\" v=\"location\"/>"
	for _, name := range []string{"template-manifest.xml", "template.bog"} {
		data, err := os.ReadFile(filepath.Join("..", "writeops", "testdata", "template", "FanCoil", name))
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if name == "template.bog" {
			if !strings.Contains(text, loc) {
				t.Fatal("binding text not found")
			}
			text = strings.Replace(text, loc, strings.NewReplacer(`"h:2"`, `"h:21"`, `v="location"/>`, `v="mid"/>`).Replace(loc), 1)
			text = strings.Replace(text, `<p n="FanAuto" t="b:Boolean" v="true"/>`, "", 1)
			text = strings.Replace(text, `<p n="ntpl$3atitle"`, inner, 1)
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
	f.Close()
	d := destructiveRig(t, nil)
	d.withContracts()
	res := d.Srv.Call("n4_deploy_template", Args{"template_file": path, "parent_ord": Folder, "name": "FC1",
		"settings": map[string]any{"Location": "FAKE-newpw"}})
	if !res.IsError || strings.Contains(res.Text+jsonText(res.Structured)+jsonText(d.Lines("audit.jsonl")), "FAKE-newpw") {
		t.Errorf("a password through a chain was accepted or shown: err=%v", res.IsError)
	}
}
