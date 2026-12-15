package scaffoldmodule

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The files of the small kit's templates/background-worker: the plumbing the overlay replaces and the worker.
const (
	bwMap = "# MODULE-MAP - ModuleA\n" +
		"| worker | rt | ModuleA-rt/src/com/example/ModuleA/BModuleAWorker.java |\n| plumbing | rt | y |\n"
	bwInclude = "<type class=\"com.example.ModuleA.BModuleAWorker\" name=\"ModuleAWorker\"/>\n"
	bwPerms   = "<permissions><name>MANAGE_EXECUTION</name></permissions>\n"
	bwPalette = "<p n=\"ModuleAWorker\" m=\"@SYM@=ModuleA\" t=\"@SYM@:ModuleAWorker\"/>\n"
	bwJava    = "package com.example.ModuleA; // Example ModuleA\n"
)

// bwKit is the small kit plus templates/background-worker: the overlay of the library fixture, like the service's.
func bwKit(t *testing.T) string {
	t.Helper()
	tb := newKit(t)
	tp := tb + "/../templates/background-worker/"
	for rel, content := range map[string]string{
		"MODULE-MAP.md":                                          bwMap,
		"ModuleA-rt/module-include.xml":                          bwInclude,
		"ModuleA-rt/module-permissions.xml":                      bwPerms,
		"ModuleA-rt/module.palette":                              bwPalette,
		"ModuleA-rt/src/com/example/ModuleA/BModuleAWorker.java": bwJava,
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

// --type background-worker starts from the library fixture and lays templates/background-worker over it: the
// overlay's files carry the module's names and replace the fixture's plumbing (the map without `type: library`).
func TestBackgroundWorkerType(t *testing.T) {
	out := t.TempDir()
	r := run(t, bwKit(t), "ColdBox", out, "--type", "background-worker", "--vendor", "Acme")
	if r.code != 0 || r.err != "" {
		t.Fatalf("code=%d err=%q", r.code, r.err)
	}
	got, m := tree(t, filepath.Join(out, "ColdBox")), "ColdBox/"
	wantFile(t, got, m+"MODULE-MAP.md", "# MODULE-MAP - ColdBox\n"+
		"| worker | rt | ColdBox-rt/src/com/acme/ColdBox/BColdBoxWorker.java |\n| plumbing | rt | y |\n")
	wantFile(t, got, m+"ColdBox-rt/module-include.xml",
		"<type class=\"com.acme.ColdBox.BColdBoxWorker\" name=\"ColdBoxWorker\"/>\n")
	wantFile(t, got, m+"ColdBox-rt/module-permissions.xml", bwPerms)
	wantFile(t, got, m+"ColdBox-rt/module.palette",
		"<p n=\"ColdBoxWorker\" m=\"cb=ColdBox\" t=\"cb:ColdBoxWorker\"/>\n")
	wantFile(t, got, m+"ColdBox-rt/src/com/acme/ColdBox/BColdBoxWorker.java",
		"package com.acme.ColdBox; // Acme ColdBox\n")
	for rel := range got {
		if strings.Contains(rel, "StationTest") || strings.Contains(rel, "MinimalLibrary") {
			t.Errorf("unexpected %s", rel)
		}
	}
}

// A kit without templates/background-worker is exit 3 naming the template, and the partial tree is removed; the
// other types never read it.
func TestBackgroundWorkerTemplateMissing(t *testing.T) {
	tb := newKit(t)
	out := t.TempDir()
	r := run(t, tb, "Foo", out, "--type", "background-worker", "--vendor", "Angeles")
	want := "scaffold-module: background-worker template not found: " + tb + "/../templates/background-worker\n" +
		"scaffold-module: removed the partial " + out + "/Foo\n"
	if r.code != 3 || r.out != "" || r.err != want {
		t.Errorf("code=%d out=%q err=%q", r.code, r.out, r.err)
	}
	if r := run(t, tb, "Bar", out, "--type", "service", "--vendor", "Angeles"); r.code != 0 {
		t.Errorf("service: code=%d err=%q", r.code, r.err)
	}
}

// --with-doc names the help page after the registered type, ColdBoxWorker; --with-offload is the logic type's.
func TestBackgroundWorkerDocAndOffload(t *testing.T) {
	tb := bwKit(t)
	for rel, content := range docKitFiles() {
		if err := os.MkdirAll(filepath.Dir(tb+"/../"+rel), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(tb+"/../"+rel, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := t.TempDir()
	r := run(t, tb, "ColdBox", out, "--type", "background-worker", "--with-doc", "--vendor", "Acme")
	if r.code != 0 || r.err != "" {
		t.Fatalf("doc: code=%d err=%q", r.code, r.err)
	}
	got := tree(t, filepath.Join(out, "ColdBox"))
	wantFile(t, got, "ColdBox/ColdBox-doc/src/doc/ColdBox-ColdBoxWorker.html",
		"<h1>ColdBoxWorker by Acme</h1>\n")
	out = t.TempDir()
	r = run(t, tb, "Foo", out, "--type", "background-worker", "--with-offload", "--vendor", "Acme")
	want := "scaffold-module: --with-offload needs --type logic; " +
		"background-worker has no async-offload component\n"
	if r.code != 2 || r.out != "" || r.err != want {
		t.Errorf("offload: code=%d out=%q err=%q", r.code, r.out, r.err)
	}
}
