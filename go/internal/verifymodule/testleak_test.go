package verifymodule

import (
	"strings"
	"testing"
)

// leakJar is a module jar whose module.xml declares com.x.A (packaged) and the classes in declared (not packaged).
func leakJar(declared ...string) string {
	types := `<type name="A" class="com.x.A"/>`
	for i, c := range declared {
		types += `<type name="T` + itoa(i) + `" class="` + c + `"/>`
	}
	return "META-INF/module.xml=<module name=\"Foo\"><types>" + types + "</types></module>" +
		"|com/x/A.class=\xca\xfe\xba\xbe\x00\x00\x00\x34|META-INF/ACMESIGN.SF=x|META-INF/ACMESIGN.RSA=x"
}

const typesCause = " (a test type: compileModuleTestJava added it to module-include.xml; revert it, types/moduleTest.md)"

// TestTypesFailNamesATestTypeLeak (#1491): a declared type with no class that sits in a test package is a
// leak of compileModuleTestJava into the production module-include.xml; the types row says so, with or
// without --src. A missing type that is no test type keeps the bare row.
func TestTypesFailNamesATestTypeLeak(t *testing.T) {
	for _, tc := range []struct {
		name, class, want string
		tree              map[string]string
		args              []string
	}{
		{"test package", "test.com.acme.BDemoTest", typesCause, nil, nil},
		{"test segment", "com.acme.test.BDemoTest", typesCause, nil, nil},
		{"listed in moduleTest-include.xml", "com.acme.BDemoCheck", typesCause,
			map[string]string{"mod/Foo-rt/moduleTest-include.xml": `<types><type name="C" class="com.acme.BDemoCheck"/></types>`},
			[]string{"--src", "@DIR@/mod"}},
		{"not a test type", "com.acme.BMissing", "", nil, nil},
		{"unlisted with --src", "com.acme.BMissing", "",
			map[string]string{"mod/Foo-rt/moduleTest-include.xml": `<types><type name="C" class="com.acme.BDemoCheck"/></types>`},
			[]string{"--src", "@DIR@/mod"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tree := map[string]string{"Foo-rt.jar": leakJar(tc.class)}
			for k, v := range tc.tree {
				tree[k] = v
			}
			write(t, dir, tree)
			code, out, _ := runMain(dir, append(append([]string{}, tc.args...), "@DIR@/Foo-rt.jar")...)
			want := "FAIL  types      @DIR@/Foo-rt.jar  1 of 2 declared types have no class; first: " + tc.class + tc.want + "\n"
			if code != 1 || !strings.Contains(out, want) {
				t.Errorf("exit %d, want 1 and the row %q in\n%s", code, want, out)
			}
		})
	}
}

// TestModuleTestRowTellsToRevert (#1491): moving the <type> line to moduleTest-include.xml is no fix, the plugin
// appends it again on the next test compile; the row names the file to revert.
func TestModuleTestRowTellsToRevert(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"Foo-rt.jar":                                  leakJar(),
		"mod/Foo-rt/module-include.xml":               `<types><type name="A" class="com.x.A"/><type name="T" class="com.x.test.BFooTest"/></types>`,
		"mod/Foo-rt/srcTest/com/x/test/BFooTest.java": "package com.x.test;\n@NiagaraType\npublic class BFooTest {}\n",
	})
	_, out, _ := runMain(dir, "--src", "@DIR@/mod", "@DIR@/Foo-rt.jar")
	want := "com.x.test.BFooTest: test type in the production module-include.xml (source @DIR@/mod/Foo-rt/srcTest/com/x/test/BFooTest.java) -- " +
		"revert the line (`git checkout -- @DIR@/mod/Foo-rt/module-include.xml`) after every moduleTest compile; moving it to " +
		"moduleTest-include.xml does not stick, compileModuleTestJava appends it again (types/moduleTest.md)\n"
	if !strings.Contains(out, "FAIL  moduletest  @DIR@/Foo-rt.jar  "+want) {
		t.Errorf("want the moduletest row %q in\n%s", want, out)
	}
	if strings.Contains(out, "move the <type> line") {
		t.Errorf("the old advice is still printed:\n%s", out)
	}
}
