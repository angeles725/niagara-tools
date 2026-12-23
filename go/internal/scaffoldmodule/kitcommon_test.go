package scaffoldmodule

import (
	"strings"
	"testing"
)

// kitCommonKitFiles is the fake kit's templates/kit-common: one core, its test, the module map and the
// dependency fragment, each with the tokens the overlay rewrites.
func kitCommonKitFiles() map[string]string {
	tp := "templates/kit-common/"
	core := tp + "kitCommon/kitCommon-rt/src/com/example/kitCommon/model/CsvCell.java"
	row := "| csv-cell | rt | kitCommon-rt/src/com/example/kitCommon/model/CsvCell.java |\n"
	test := tp + "kitCommon/kitCommon-rt/srcTest/test/com/example/kitCommon/model/CsvCellTest.java"
	return map[string]string{
		tp + "fragments/gradle-deps.txt": "  api(project(\":kitCommon-rt\"))\n",
		tp + "kitCommon/MODULE-MAP.md":   "# MODULE-MAP — kitCommon\n" + row,
		core:                             "package com.example.kitCommon.model; // Example\n",
		test:                             "package com.example.kitCommon.model;\n",
	}
}

// kitCommonArgs is the command line of a type that carries kitCommon: the service only with its export sample.
func kitCommonArgs(typ, out string) []string {
	args := []string{"ColdBox", out, "--type", typ, "--vendor", "Acme"}
	if typ == "service" {
		args = append(args, "--with-sample", "export")
	}
	return args
}

// The dashboard and the service's export sample emit the kitCommon module beside the module's root, under the vendor's
// package, and the -rt gradle file depends on it right after baja (issue #1572); the other types emit none of it.
func TestKitCommonOverlay(t *testing.T) {
	for _, typ := range []string{"dashboard", "service"} {
		out := t.TempDir()
		if r := run(t, newKit(t), kitCommonArgs(typ, out)...); r.code != 0 || r.err != "" {
			t.Fatalf("%s: code=%d err=%q", typ, r.code, r.err)
		}
		got := tree(t, out+"/ColdBox")
		wantFile(t, got, "kitCommon/kitCommon-rt/src/com/acme/kitCommon/model/CsvCell.java",
			"package com.acme.kitCommon.model; // Acme\n")
		wantFile(t, got, "kitCommon/kitCommon-rt/srcTest/test/com/acme/kitCommon/model/CsvCellTest.java",
			"package com.acme.kitCommon.model;\n")
		wantFile(t, got, "kitCommon/MODULE-MAP.md",
			"# MODULE-MAP — kitCommon\n| csv-cell | rt | kitCommon-rt/src/com/acme/kitCommon/model/CsvCell.java |\n")
		gradle := got["ColdBox/ColdBox-rt/ColdBox-rt.gradle.kts"]
		if !strings.Contains(gradle, "api(\":baja\")\n  api(project(\":kitCommon-rt\"))\n") {
			t.Errorf("%s: gradle file lacks the dependency after baja:\n%s", typ, gradle)
		}
	}
	for _, typ := range []string{"logic", "driver", "library"} {
		out := t.TempDir()
		if r := run(t, newKit(t), "ColdBox", out, "--type", typ, "--vendor", "Acme"); r.code != 0 || r.err != "" {
			t.Fatalf("%s: code=%d err=%q", typ, r.code, r.err)
		}
		for rel := range tree(t, out+"/ColdBox") {
			if strings.Contains(rel, "kitCommon") {
				t.Errorf("%s emitted %s", typ, rel)
			}
		}
	}
}

// A kit without the template is exit 3 naming it, and the partial destination is removed.
func TestKitCommonTemplateMissing(t *testing.T) {
	out := t.TempDir()
	r := run(t, newKit(t, "templates/kit-common"), kitCommonArgs("service", out)...)
	if r.code != ExitEnv || !strings.Contains(r.err, "the kit-common template is missing: ") {
		t.Fatalf("code=%d err=%q", r.code, r.err)
	}
	if got := tree(t, out); len(got) != 0 {
		t.Errorf("partial destination left: %v", keys(got))
	}
}
