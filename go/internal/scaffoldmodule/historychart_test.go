package scaffoldmodule

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The files of the small kit's templates/history-chart: the plumbing the overlay replaces, a -ux part the library
// fixture does not have, and files that carry every token the rules rewrite.
const (
	hcMap = "# MODULE-MAP - ModuleA\ntype: library\n" +
		"| history | rt | ModuleA-rt/src/com/example/ModuleA/history/HistoryReader.java |\n| plumbing | rt, ux | y |\n"
	hcReader  = "package com.example.ModuleA.history; // Example ModuleA\n"
	hcInclude = "<type class=\"com.example.ModuleA.ux.BModuleAHistoryServlet\" name=\"ModuleAHistoryServlet\"/>\n"
	hcPalette = "<p n=\"ModuleAHistoryServlet\" m=\"@SYM@=ModuleA\" t=\"@SYM@:ModuleAHistoryServlet\"/>\n"
	hcConfig  = "var ModuleAConfig = { apiBase: '/modulea/api' };\n"
)

var hcFiles = map[string]string{
	"MODULE-MAP.md":                 hcMap,
	"ModuleA-rt/module-include.xml": "<types/>\n",
	"ModuleA-rt/src/com/example/ModuleA/history/HistoryReader.java": hcReader,
	"ModuleA-ux/module-include.xml":                                 hcInclude,
	"ModuleA-ux/module.palette":                                     hcPalette,
	"ModuleA-ux/src/rc/js/config.js":                                hcConfig,
}

// hcKit is the small kit plus templates/history-chart: an overlay of the library fixture, like the service's.
func hcKit(t *testing.T) string {
	t.Helper()
	tb := newKit(t)
	for rel, content := range hcFiles {
		path := tb + "/../templates/history-chart/" + rel
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return tb
}

// --type history-chart starts from the library fixture and lays templates/history-chart over it: the overlay's files
// carry the module's names, add the -ux part and replace the fixture's plumbing (the map without `type: library`).
func TestHistoryChartType(t *testing.T) {
	out := t.TempDir()
	r := run(t, hcKit(t), "ColdBox", out, "--type", "history-chart", "--vendor", "Acme")
	if r.code != 0 || r.err != "" {
		t.Fatalf("code=%d err=%q", r.code, r.err)
	}
	got, m := tree(t, filepath.Join(out, "ColdBox")), "ColdBox/"
	wantFile(t, got, m+"MODULE-MAP.md", "# MODULE-MAP - ColdBox\ntype: library\n"+
		"| history | rt | ColdBox-rt/src/com/acme/ColdBox/history/HistoryReader.java |\n| plumbing | rt, ux | y |\n")
	wantFile(t, got, m+"ColdBox-rt/module-include.xml", "<types/>\n")
	wantFile(t, got, m+"ColdBox-rt/src/com/acme/ColdBox/history/HistoryReader.java",
		"package com.acme.ColdBox.history; // Acme ColdBox\n")
	wantFile(t, got, m+"ColdBox-ux/module-include.xml",
		"<type class=\"com.acme.ColdBox.ux.BColdBoxHistoryServlet\" name=\"ColdBoxHistoryServlet\"/>\n")
	wantFile(t, got, m+"ColdBox-ux/module.palette",
		"<p n=\"ColdBoxHistoryServlet\" m=\"cb=ColdBox\" t=\"cb:ColdBoxHistoryServlet\"/>\n")
	wantFile(t, got, m+"ColdBox-ux/src/rc/js/config.js", "var ColdBoxConfig = { apiBase: '/coldbox/api' };\n")
	for rel := range got {
		if strings.Contains(rel, "StationTest") || strings.Contains(rel, "MinimalLibrary") {
			t.Errorf("unexpected %s", rel)
		}
	}
}

// A kit without templates/history-chart is exit 3 naming the template, and the partial tree is removed; the other
// types never read it.
func TestHistoryChartTemplateMissing(t *testing.T) {
	tb := newKit(t)
	out := t.TempDir()
	r := run(t, tb, "Foo", out, "--type", "history-chart", "--vendor", "Angeles")
	want := "scaffold-module: history-chart template not found: " + tb + "/../templates/history-chart\n" +
		"scaffold-module: removed the partial " + out + "/Foo\n"
	if r.code != 3 || r.out != "" || r.err != want {
		t.Errorf("code=%d out=%q err=%q", r.code, r.out, r.err)
	}
	if r := run(t, tb, "Bar", out, "--type", "service", "--vendor", "Angeles"); r.code != 0 {
		t.Errorf("service: code=%d err=%q", r.code, r.err)
	}
}

// The history-chart module has no component type of its own to document and no async-offload component: both
// options are refused at the usage step, before anything is written.
func TestHistoryChartRefusesDocAndOffload(t *testing.T) {
	tb := hcKit(t)
	out := t.TempDir()
	r := run(t, tb, "Foo", out, "--type", "history-chart", "--with-offload", "--vendor", "Acme")
	want := "scaffold-module: --with-offload needs --type logic; history-chart has no async-offload component\n"
	if r.code != 2 || r.out != "" || r.err != want {
		t.Errorf("offload: code=%d out=%q err=%q", r.code, r.out, r.err)
	}
	r = run(t, tb, "Foo", out, "--type", "history-chart", "--with-doc", "--vendor", "Acme")
	want = "scaffold-module: --with-doc needs a type that registers a component type; history-chart has none\n"
	if r.code != 2 || r.out != "" || r.err != want {
		t.Errorf("doc: code=%d out=%q err=%q", r.code, r.out, r.err)
	}
	if _, err := os.Stat(out + "/Foo"); err == nil {
		t.Errorf("a refused run left %s/Foo", out)
	}
}
