package scaffoldmodule

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// dataType is one of the data-access types (templates/rpc-endpoint, servlet-data, bajascript-data): the registered
// component types its -rt part declares, and files it must emit. They start from the library fixture and lay their
// template over it, as the service does (typeoverlay.go).
type dataType struct {
	name  string
	types []string // registered type names, each with its B<name>.java source in -rt
	files []string // paths below <Module>/<Module>, written with the module name ColdBox and the vendor package acme
}

var dataTypes = []dataType{
	{"rpc-endpoint", []string{"ColdBoxEndpoint"}, []string{
		"ColdBox-rt/src/com/acme/ColdBox/model/RpcPayload.java",
		"ColdBox-rt/src/com/acme/ColdBox/model/RpcAccess.java",
		"ColdBox-rt/src/com/acme/ColdBox/model/RpcReply.java",
		"ColdBox-rt/srcTest/test/com/acme/ColdBox/model/RpcPayloadTest.java",
		"ColdBox-rt/src/rc/js/rpcClient.js",
		"ColdBox-rt/src/rc/js/rpcShape.js",
		"ColdBox-rt/srcTest/rc/rpcShape.test.js",
	}},
	{"servlet-data", []string{"ColdBoxDataServlet"}, []string{
		"ColdBox-rt/src/com/acme/ColdBox/model/DataQuery.java",
		"ColdBox-rt/src/com/acme/ColdBox/model/DataAccess.java",
		"ColdBox-rt/src/com/acme/ColdBox/model/DataReply.java",
		"ColdBox-rt/src/com/acme/ColdBox/model/DataRoute.java",
		"ColdBox-rt/src/com/acme/ColdBox/model/JsonOut.java",
		"ColdBox-rt/srcTest/test/com/acme/ColdBox/model/DataQueryTest.java",
	}},
	{"bajascript-data", []string{"ColdBoxDataPanel"}, []string{
		"ColdBox-rt/src/com/acme/ColdBox/model/PanelPoints.java",
		"ColdBox-rt/srcTest/test/com/acme/ColdBox/model/PanelPointsTest.java",
		"ColdBox-ux/src/com/acme/ColdBox/ux/BColdBoxDataView.java",
		"ColdBox-ux/src/rc/js/ColdBoxWatch.js",
		"ColdBox-ux/src/rc/js/watchShape.js",
		"ColdBox-ux/srcTest/rc/spec/watchShape.test.js",
		"ColdBox-ux/srcTest/rc/spec/ColdBoxWatch.test.js",
	}},
}

// leftover finds a template token or a fixture name in an emitted file.
var leftover = regexp.MustCompile(`ModuleA|modulea|com\.example|@[A-Z_]+@|Angeles|MinimalLibrary`)

// Each data type scaffolds from the real kit: its files carry the module's names, its registered types have
// sources, the map declares no library kind, and no template token or fixture name is left in any file.
func TestDataTypesEmitFromTheRealKit(t *testing.T) {
	kit, err := filepath.Abs("../../../build-n4-module-kit")
	if err != nil {
		t.Fatal(err)
	}
	for _, dt := range dataTypes {
		t.Run(dt.name, func(t *testing.T) {
			out := t.TempDir()
			r := run(t, kit+"/toolbelt", "ColdBox", out, "--type", dt.name, "--vendor", "Acme")
			if r.code != 0 || r.err != "" {
				t.Fatalf("code=%d err=%q", r.code, r.err)
			}
			got, base := tree(t, filepath.Join(out, "ColdBox")), "ColdBox/"
			for _, f := range dt.files {
				if _, ok := got[base+f]; !ok {
					t.Errorf("missing %s", f)
				}
			}
			include := got[base+"ColdBox-rt/module-include.xml"]
			for _, typ := range dt.types {
				if !strings.Contains(include, `name="`+typ+`"`) {
					t.Errorf("module-include.xml does not register %s:\n%s", typ, include)
				}
				if _, ok := got[base+"ColdBox-rt/src/com/acme/ColdBox/B"+typ+".java"]; !ok {
					t.Errorf("no source for %s", typ)
				}
			}
			if strings.Contains(got[base+"MODULE-MAP.md"], "type: library") {
				t.Error("the module map still declares type: library")
			}
			for rel, text := range got {
				if m := leftover.FindString(text); m != "" && !strings.HasSuffix(rel, ".jar") {
					t.Errorf("%s keeps %q", rel, m)
				}
			}
		})
	}
}

// A kit without a data type's template is exit 3 naming that template, and the partial tree is removed.
func TestDataTemplateMissing(t *testing.T) {
	tb := newKit(t)
	for _, dt := range dataTypes {
		out := t.TempDir()
		r := run(t, tb, "Foo", out, "--type", dt.name, "--vendor", "Angeles")
		want := "scaffold-module: " + dt.name + " template not found: " + tb + "/../templates/" + dt.name + "/files\n" +
			"scaffold-module: removed the partial " + out + "/Foo\n"
		if r.code != 3 || r.out != "" || r.err != want {
			t.Errorf("%s: code=%d out=%q err=%q", dt.name, r.code, r.out, r.err)
		}
		if _, err := os.Stat(filepath.Join(out, "Foo")); err == nil {
			t.Errorf("%s: the partial tree stays", dt.name)
		}
	}
}

// --with-doc names the page after the type the module registers (docSuffix), so the page and the type agree.
func TestDataTypesDocPageFollowsTheRegisteredType(t *testing.T) {
	kit, err := filepath.Abs("../../../build-n4-module-kit")
	if err != nil {
		t.Fatal(err)
	}
	for _, dt := range dataTypes {
		out := t.TempDir()
		r := run(t, kit+"/toolbelt", "ColdBox", out, "--type", dt.name, "--vendor", "Acme", "--with-doc")
		if r.code != 0 || r.err != "" {
			t.Fatalf("%s: code=%d err=%q", dt.name, r.code, r.err)
		}
		got := tree(t, filepath.Join(out, "ColdBox"))
		if _, ok := got["ColdBox/ColdBox-doc/src/doc/ColdBox-"+dt.types[0]+".html"]; !ok {
			t.Errorf("%s: no help page for %s: %v", dt.name, dt.types[0], keys(got))
		}
	}
}
