package scaffoldmodule

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The files of the small kit's templates/wb-field-editor: both parts of the overlay, with the tokens a run replaces.
const (
	wbMap = "# MODULE-MAP - ModuleA\n" +
		"| range-value | rt | ModuleA-rt/src/com/example/ModuleA/BModuleARange.java |\n" +
		"| range-editor | wb | ModuleA-wb/src/com/example/ModuleA/wb/BModuleARangeFE.java |\n| plumbing | rt, wb | y |\n"
	wbRtInclude = "<type class=\"com.example.ModuleA.BModuleARange\" name=\"ModuleARange\"/>\n"
	wbWbInclude = "<type class=\"com.example.ModuleA.wb.BModuleARangeFE\" name=\"ModuleARangeFE\">" +
		"<agent><on type=\"ModuleA:ModuleARange\"/></agent></type>\n"
	wbPalette = "<p n=\"ModuleABand\" m=\"@SYM@=ModuleA\" t=\"@SYM@:ModuleABand\"/>\n"
)

// wbKit is the small kit plus templates/wb-field-editor: the overlay of the library fixture, with an -rt and a
// -wb part.
func wbKit(t *testing.T) string {
	t.Helper()
	tb := newKit(t)
	tp := tb + "/../templates/wb-field-editor/"
	for rel, content := range map[string]string{
		"MODULE-MAP.md":                                              wbMap,
		"ModuleA-rt/module-include.xml":                              wbRtInclude,
		"ModuleA-rt/module.palette":                                  wbPalette,
		"ModuleA-rt/src/com/example/ModuleA/BModuleARange.java":      "package com.example.ModuleA; // Example ModuleA\n",
		"ModuleA-wb/module-include.xml":                              wbWbInclude,
		"ModuleA-wb/ModuleA-wb.gradle.kts":                           "api(project(\":ModuleA-rt\")) // ModuleA-wb\n",
		"ModuleA-wb/src/com/example/ModuleA/wb/BModuleARangeFE.java": "package com.example.ModuleA.wb; // ModuleA\n",
	} {
		if err := os.MkdirAll(filepath.Dir(tp+rel), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(tp+rel, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return tb
}

// --type wb starts from the library fixture and lays templates/wb-field-editor over it: an -rt and a -wb part whose
// paths and text carry the module's names, and a map without `type: library` (the module registers types).
func TestWbType(t *testing.T) {
	out := t.TempDir()
	r := run(t, wbKit(t), "ColdBox", out, "--type", "wb", "--vendor", "Acme")
	if r.code != 0 || r.err != "" {
		t.Fatalf("code=%d err=%q", r.code, r.err)
	}
	got, m := tree(t, filepath.Join(out, "ColdBox")), "ColdBox/"
	wantFile(t, got, m+"MODULE-MAP.md", "# MODULE-MAP - ColdBox\n"+
		"| range-value | rt | ColdBox-rt/src/com/acme/ColdBox/BColdBoxRange.java |\n"+
		"| range-editor | wb | ColdBox-wb/src/com/acme/ColdBox/wb/BColdBoxRangeFE.java |\n| plumbing | rt, wb | y |\n")
	wantFile(t, got, m+"ColdBox-rt/module-include.xml",
		"<type class=\"com.acme.ColdBox.BColdBoxRange\" name=\"ColdBoxRange\"/>\n")
	wantFile(t, got, m+"ColdBox-rt/module.palette", "<p n=\"ColdBoxBand\" m=\"cb=ColdBox\" t=\"cb:ColdBoxBand\"/>\n")
	wantFile(t, got, m+"ColdBox-wb/module-include.xml",
		"<type class=\"com.acme.ColdBox.wb.BColdBoxRangeFE\" name=\"ColdBoxRangeFE\">"+
			"<agent><on type=\"ColdBox:ColdBoxRange\"/></agent></type>\n")
	wantFile(t, got, m+"ColdBox-wb/ColdBox-wb.gradle.kts", "api(project(\":ColdBox-rt\")) // ColdBox-wb\n")
	wantFile(t, got, m+"ColdBox-wb/src/com/acme/ColdBox/wb/BColdBoxRangeFE.java",
		"package com.acme.ColdBox.wb; // ColdBox\n")
	wantFile(t, got, m+"ColdBox-rt/src/com/acme/ColdBox/BColdBoxRange.java", "package com.acme.ColdBox; // Acme ColdBox\n")
	for rel := range got {
		for _, left := range []string{"StationTest", "MinimalLibrary", "kitCommon"} {
			if strings.Contains(rel, left) {
				t.Errorf("unexpected %s", rel)
			}
		}
	}
}

// A kit without templates/wb-field-editor is exit 3 naming the template, and the partial tree is removed; the other
// types never read it.
func TestWbTemplateMissing(t *testing.T) {
	tb := newKit(t)
	out := t.TempDir()
	r := run(t, tb, "Foo", out, "--type", "wb", "--vendor", "Angeles")
	want := "scaffold-module: wb-field-editor template not found: " + tb + "/../templates/wb-field-editor\n" +
		"scaffold-module: removed the partial " + out + "/Foo\n"
	if r.code != 3 || r.out != "" || r.err != want {
		t.Errorf("code=%d out=%q err=%q", r.code, r.out, r.err)
	}
	if r := run(t, tb, "Bar", out, "--type", "service", "--vendor", "Angeles"); r.code != 0 {
		t.Errorf("service: code=%d err=%q", r.code, r.err)
	}
}

// --with-doc names the help page after the registered component, ColdBoxBand; --with-offload is the logic type's.
func TestWbDocAndOffload(t *testing.T) {
	tb := wbKit(t)
	for rel, content := range docKitFiles() {
		if err := os.MkdirAll(filepath.Dir(tb+"/../"+rel), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(tb+"/../"+rel, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := t.TempDir()
	r := run(t, tb, "ColdBox", out, "--type", "wb", "--with-doc", "--vendor", "Acme")
	if r.code != 0 || r.err != "" {
		t.Fatalf("doc: code=%d err=%q", r.code, r.err)
	}
	wantFile(t, tree(t, filepath.Join(out, "ColdBox")), "ColdBox/ColdBox-doc/src/doc/ColdBox-ColdBoxBand.html",
		"<h1>ColdBoxBand by Acme</h1>\n")
	out = t.TempDir()
	r = run(t, tb, "Foo", out, "--type", "wb", "--with-offload", "--vendor", "Acme")
	want := "scaffold-module: --with-offload needs --type logic; wb has no async-offload component\n"
	if r.code != 2 || r.out != "" || r.err != want {
		t.Errorf("offload: code=%d out=%q err=%q", r.code, r.out, r.err)
	}
}
