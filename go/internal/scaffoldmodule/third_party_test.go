package scaffoldmodule

import (
	"path/filepath"
	"strings"
	"testing"
)

// thirdPartyKitFiles is the third-party type's part of the small kit: the library fixture it starts from (the
// Gradle wrapper makes it a fixture, the plumbing files are what the overlay replaces) and templates/library-module,
// a wrapper part with its licence files and a consumer part that depends on it.
func thirdPartyKitFiles() map[string]string {
	mapText := "# MODULE-MAP - ModuleA\ntype: library\n| consumer | rt | ModuleAConsumer-rt/x |\n"
	tp := "templates/library-module/"
	wrap, use := "ModuleA-rt/src/com/example/ModuleA/", "ModuleAConsumer-rt/src/com/example/ModuleAConsumer/"
	return map[string]string{
		tp + "MODULE-MAP.md":                                    mapText,
		tp + "ModuleA-rt/ModuleA-rt.gradle.kts":                 "uberjar(\"g:a:1\") // ModuleA Example\n",
		tp + "ModuleA-rt/third-party/LICENSE-gson.txt":          "licence of gson\n",
		tp + wrap + "ModuleAWrapper.java":                       "package com.example.ModuleA; // Example\n",
		tp + "ModuleAConsumer-rt/ModuleAConsumer-rt.gradle.kts": "api(project(\":ModuleA-rt\")) // ModuleAConsumer\n",
		tp + use + "ModuleAConsumerUse.java":                    "package com.example.ModuleAConsumer;\n",
	}
}

// --type third-party starts from the library fixture and lays templates/library-module over it: the wrapper part
// with its embedded-library line and licence files, and a consumer part, all carrying the module's names.
func TestThirdPartyType(t *testing.T) {
	out := t.TempDir()
	r := run(t, newKit(t), "Json", out, "--type", "third-party", "--vendor", "Acme")
	if r.code != 0 || r.err != "" {
		t.Fatalf("code=%d err=%q", r.code, r.err)
	}
	got, m := tree(t, filepath.Join(out, "Json")), "Json/"
	wantFile(t, got, m+"MODULE-MAP.md", "# MODULE-MAP - Json\ntype: library\n| consumer | rt | JsonConsumer-rt/x |\n")
	wantFile(t, got, m+"Json-rt/Json-rt.gradle.kts", "uberjar(\"g:a:1\") // Json Acme\n")
	wantFile(t, got, m+"Json-rt/third-party/LICENSE-gson.txt", "licence of gson\n")
	wantFile(t, got, m+"Json-rt/src/com/acme/Json/JsonWrapper.java", "package com.acme.Json; // Acme\n")
	wantFile(t, got, m+"JsonConsumer-rt/JsonConsumer-rt.gradle.kts", "api(project(\":Json-rt\")) // JsonConsumer\n")
	use := m + "JsonConsumer-rt/src/com/acme/JsonConsumer/JsonConsumerUse.java"
	wantFile(t, got, use, "package com.acme.JsonConsumer;\n")
	for rel := range got {
		if strings.Contains(rel, "MinimalLibrary") || strings.Contains(rel, "ModuleA") {
			t.Errorf("unexpected %s: a fixture or template name is left", rel)
		}
	}
}

// The third-party module registers no component type, so --with-doc is refused (exit 2) before anything is written.
func TestThirdPartyRefusesWithDoc(t *testing.T) {
	out := t.TempDir()
	r := run(t, newKit(t), "Json", out, "--type", "third-party", "--with-doc", "--vendor", "Acme")
	want := "scaffold-module: --with-doc needs a type that registers a component type; third-party has none\n"
	if r.code != 2 || r.out != "" || r.err != want {
		t.Errorf("code=%d out=%q err=%q, want 2 and %q", r.code, r.out, r.err, want)
	}
	if got := tree(t, out); len(got) != 0 {
		t.Errorf("a refused run wrote %v", got)
	}
}

// A kit without templates/library-module is exit 3 naming the template; the other types never read it.
func TestThirdPartyTemplateMissing(t *testing.T) {
	tb := newKit(t, "templates/library-module")
	out := t.TempDir()
	r := run(t, tb, "Foo", out, "--type", "third-party", "--vendor", "Angeles")
	want := "scaffold-module: library-module template not found: " + tb + "/../templates/library-module\n" +
		"scaffold-module: removed the partial " + out + "/Foo\n"
	if r.code != 3 || r.out != "" || r.err != want {
		t.Errorf("code=%d out=%q err=%q", r.code, r.out, r.err)
	}
	if r := run(t, tb, "Bar", out, "--type", "library", "--vendor", "Angeles"); r.code != 0 {
		t.Errorf("library: code=%d err=%q", r.code, r.err)
	}
}
