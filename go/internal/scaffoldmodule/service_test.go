package scaffoldmodule

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// serviceKitFiles is the service type's part of the small kit: the library fixture it starts from (the Gradle
// wrapper makes it a fixture, the plumbing files are what the overlay replaces), templates/service (the default) and
// templates/service-job (--with-sample export).
func serviceKitFiles() map[string]string {
	fx := "fixtures/MinimalLibrary/"
	files := map[string]string{
		fx + "gradle/wrapper/gradle-wrapper.jar":                             string(jarBytes),
		fx + "gradlew":                                                       "#!/bin/sh\n",
		fx + "MinimalLibrary/MODULE-MAP.md":                                  "# MODULE-MAP - MinimalLibrary\ntype: library\n",
		fx + "MinimalLibrary/MinimalLibrary-rt/module-include.xml":           "<types/>\n",
		fx + "MinimalLibrary/MinimalLibrary-rt/MinimalLibrary-rt.gradle.kts": "// MinimalLibrary-rt Angeles\n",
	}
	for tp, class := range map[string]string{"templates/service/": "BModuleAService", "templates/service-job/": "BModuleAExportJob"} {
		files[tp+"MODULE-MAP.md"] = "# MODULE-MAP - ModuleA\n| service | rt | ModuleA-rt/src/com/example/ModuleA/" + class + ".java |\n| plumbing | rt | y |\n"
		files[tp+"ModuleA-rt/ModuleA-rt.gradle.kts"] = "deps {\n  api(\":baja\")\n}\n"
		files[tp+"ModuleA-rt/module-include.xml"] = "<type class=\"com.example.ModuleA." + class + "\" name=\"ModuleAService\"/>\n"
		files[tp+"ModuleA-rt/module.palette"] = "<p n=\"ModuleAService\" m=\"@SYM@=ModuleA\" t=\"@SYM@:ModuleAService\"/>\n"
		files[tp+"ModuleA-rt/src/com/example/ModuleA/"+class+".java"] = "package com.example.ModuleA; // Example ModuleA\n"
	}
	return files
}

// --type service starts from the library fixture and lays one overlay over it: templates/service by default,
// templates/service-job with --with-sample export. The overlay's files carry the module's names and replace the
// fixture's plumbing (the map without its `type: library` line). Only the sample depends on kitCommon.
func TestServiceType(t *testing.T) {
	for _, c := range []struct {
		args      []string
		class     string
		kitCommon bool
	}{
		{nil, "BColdBoxService", false},
		{[]string{"--with-sample", "export"}, "BColdBoxExportJob", true},
	} {
		out := t.TempDir()
		args := append([]string{"ColdBox", out, "--type", "service", "--vendor", "Acme"}, c.args...)
		r := run(t, newKit(t), args...)
		if r.code != 0 || r.err != "" {
			t.Fatalf("%v: code=%d err=%q", c.args, r.code, r.err)
		}
		got, m := tree(t, filepath.Join(out, "ColdBox")), "ColdBox/"
		wantFile(t, got, m+"MODULE-MAP.md", "# MODULE-MAP - ColdBox\n| service | rt | ColdBox-rt/src/com/acme/ColdBox/"+c.class+".java |\n| plumbing | rt | y |\n")
		wantFile(t, got, m+"ColdBox-rt/module-include.xml", "<type class=\"com.acme.ColdBox."+c.class+"\" name=\"ColdBoxService\"/>\n")
		wantFile(t, got, m+"ColdBox-rt/module.palette", "<p n=\"ColdBoxService\" m=\"cb=ColdBox\" t=\"cb:ColdBoxService\"/>\n")
		wantFile(t, got, m+"ColdBox-rt/src/com/acme/ColdBox/"+c.class+".java", "package com.acme.ColdBox; // Acme ColdBox\n")
		depends := strings.Contains(got[m+"ColdBox-rt/ColdBox-rt.gradle.kts"], "kitCommon")
		emitted := false
		for rel := range got {
			emitted = emitted || strings.HasPrefix(rel, "kitCommon/")
			if strings.Contains(rel, "StationTest") || strings.Contains(rel, "MinimalLibrary") {
				t.Errorf("unexpected %s", rel)
			}
		}
		if depends != c.kitCommon || emitted != c.kitCommon {
			t.Errorf("%v: kitCommon dependency=%v module=%v, want %v", c.args, depends, emitted, c.kitCommon)
		}
	}
}

// A type without that sample is refused by name with the usage exit code, and nothing is created.
func TestWithSampleRefused(t *testing.T) {
	cases := []struct{ typ, sample, err string }{
		{"logic", "export", "scaffold-module: --with-sample needs --type service; logic has no sample\n"},
		{"dashboard", "export", "scaffold-module: --with-sample needs --type service; dashboard has no sample\n"},
		{"library", "", "scaffold-module: --with-sample needs --type service; library has no sample\n"},
		{"service", "import", "scaffold-module: unknown --with-sample: import (--type service has: export)\n"},
		{"service", "", "scaffold-module: unknown --with-sample:  (--type service has: export)\n"},
	}
	tb := newKit(t)
	for _, c := range cases {
		out := filepath.Join(t.TempDir(), "out")
		r := run(t, tb, "Foo", out, "--type", c.typ, "--with-sample", c.sample, "--vendor", "Acme")
		if r.code != ExitUsage || r.out != "" || r.err != c.err {
			t.Errorf("%s %q: code=%d out=%q err=%q", c.typ, c.sample, r.code, r.out, r.err)
		}
		if got := tree(t, out); len(got) != 0 {
			t.Errorf("%s %q: a refused run wrote %v", c.typ, c.sample, keys(got))
		}
	}
	r := run(t, tb, "Foo", t.TempDir(), "--type", "service", "--with-sample")
	if r.code != ExitUsage || r.out != "" || r.err != usageWant || !strings.Contains(usageWant, "[--with-sample export]") {
		t.Errorf("no value: code=%d out=%q err=%q", r.code, r.out, r.err)
	}
}

// A kit without the overlay a run needs is exit 3 naming the template, and the partial tree is removed; the other
// overlay and the other types never read it.
func TestServiceTemplateMissing(t *testing.T) {
	for template, args := range map[string][]string{"service": nil, "service-job": {"--with-sample", "export"}} {
		tb := newKit(t, "templates/"+template)
		out := t.TempDir()
		r := run(t, tb, append([]string{"Foo", out, "--type", "service", "--vendor", "Angeles"}, args...)...)
		want := "scaffold-module: " + template + " template not found: " + tb + "/../templates/" + template + "\n" +
			"scaffold-module: removed the partial " + out + "/Foo\n"
		if r.code != 3 || r.out != "" || r.err != want {
			t.Errorf("%s: code=%d out=%q err=%q", template, r.code, r.out, r.err)
		}
		if r := run(t, tb, "Bar", out, "--type", "driver", "--vendor", "Angeles"); r.code != 0 {
			t.Errorf("driver: code=%d err=%q", r.code, r.err)
		}
	}
}

// The real kit's default service: exactly these files, no export sample and no kitCommon.
func TestRealKitMinimalService(t *testing.T) {
	kit, err := filepath.Abs("../../../build-n4-module-kit")
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if r := run(t, kit+"/toolbelt", "ModuleA", out, "--type", "service", "--vendor", "Example"); r.code != 0 || r.err != "" {
		t.Fatalf("code=%d err=%q", r.code, r.err)
	}
	got := tree(t, filepath.Join(out, "ModuleA"))
	rt := "ModuleA/ModuleA-rt/"
	want := []string{
		"ModuleA/MODULE-MAP.md", rt + "ModuleA-rt.gradle.kts", rt + "module-include.xml", rt + "module-permissions.xml",
		rt + "module.lexicon", rt + "module.palette", rt + "src/com/example/ModuleA/BModuleAService.java",
		rt + "src/com/example/ModuleA/model/ModuleAGate.java",
		rt + "srcTest/test/com/example/ModuleA/model/ModuleAGateTest.java",
	}
	var module []string
	for _, rel := range keys(got) {
		if strings.HasPrefix(rel, "ModuleA/") {
			module = append(module, rel)
		}
		if strings.HasPrefix(rel, "kitCommon/") || strings.Contains(got[rel], "kitCommon") {
			t.Errorf("%s: kitCommon in a minimal service", rel)
		}
	}
	sort.Strings(want)
	if strings.Join(module, "\n") != strings.Join(want, "\n") {
		t.Errorf("module files:\n got %v\nwant %v", module, want)
	}
}
