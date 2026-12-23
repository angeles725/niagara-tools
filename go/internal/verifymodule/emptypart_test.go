package verifymodule

import (
	"strings"
	"testing"
)

const emptyMx = "META-INF/module.xml=<module><types/></module>|META-INF/A.SF=x|META-INF/A.RSA=x"

func emptyPartMap(decl string) string {
	return "# MODULE-MAP\n\nmodularity: strict\n" + decl + "\n\n| Concern | Part | Files | Tests | Change here when |\n"
}

// TestDeclaredEmptyPart (#1744): "empty-part: <profile> — <reason>" in the --src module's MODULE-MAP.md turns the
// bytecode FAIL of that part's class-less jar into an INFO row quoting the reason, for that part only.
func TestDeclaredEmptyPart(t *testing.T) {
	const why = "kept for the module's dependents"
	for _, tc := range []struct {
		name, decl, jar, entries string
		code                     int
		has, hasNot              []string
	}{
		{"declared", "empty-part: ux — " + why, "Foo-ux.jar", emptyMx, 0,
			[]string{"INFO  bytecode   @DIR@/Foo-ux.jar  no .class entries, declared empty (MODULE-MAP.md:4 empty-part: ux): " + why + "\n"},
			[]string{"FAIL", "has no "}},
		{"another part", "empty-part: ux — " + why, "Foo-rt.jar", emptyMx, 1,
			[]string{"FAIL  bytecode   @DIR@/Foo-rt.jar  no .class entries\n"}, []string{"INFO", "empty-part"}},
		{"no declaration", "", "Foo-ux.jar", emptyMx, 1,
			[]string{"FAIL  bytecode   @DIR@/Foo-ux.jar  no .class entries\n", "has no @DIR@/src/Foo-ux/src"}, []string{"INFO"}},
		{"no reason", "empty-part: ux", "Foo-ux.jar", emptyMx, 1,
			[]string{"FAIL  bytecode   @DIR@/Foo-ux.jar  no .class entries; MODULE-MAP.md:4: empty-part refused: no reason (want empty-part: <profile> — <reason>)\n"},
			[]string{"INFO"}},
		{"unknown profile", "empty-part: uxx — " + why, "Foo-ux.jar", emptyMx, 1,
			[]string{"FAIL  bytecode   @DIR@/Foo-ux.jar  no .class entries; MODULE-MAP.md:4: empty-part refused: unknown profile \"uxx\" (want rt, ux, wb, se or doc)\n"},
			[]string{"INFO"}},
		{"stale: classes", "empty-part: ux — " + why, "Foo-ux.jar", emptyMx + "|a/B.class=\xca\xfe\xba\xbe\x00\x00\x00\x34", 0,
			[]string{"PASS  bytecode", "WARN  empty-part  @DIR@/Foo-ux.jar  stale declaration (MODULE-MAP.md:4): the part holds 1 class, 0 rc files, 0 types; remove the empty-part line\n"},
			[]string{"INFO"}},
		{"stale: rc files", "empty-part: ux — " + why, "Foo-ux.jar", emptyMx + "|rc/a.js=x", 1,
			[]string{"FAIL  bytecode   @DIR@/Foo-ux.jar  no .class entries\n", "the part holds 0 classes, 1 rc file, 0 types"},
			[]string{"INFO"}},
		{"stale: types", "empty-part: ux — " + why, "Foo-ux.jar",
			strings.Replace(emptyMx, "<types/>", `<types><type name="A" class="a.B"/></types>`, 1), 1,
			[]string{"FAIL  bytecode", "the part holds 0 classes, 0 rc files, 1 type;"}, []string{"INFO"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, map[string]string{"src/MODULE-MAP.md": emptyPartMap(tc.decl), "src/Foo-ux/module-include.xml": "<types/>\n",
				"src/Foo-rt/module-include.xml": "<types/>\n", tc.jar: tc.entries})
			code, out, errs := runMain(dir, "--src", "@DIR@/src", "@DIR@/"+tc.jar)
			all := out + errs
			if code != tc.code {
				t.Errorf("exit %d, want %d", code, tc.code)
			}
			for _, s := range tc.has {
				if !strings.Contains(all, s) {
					t.Errorf("missing %q in:\n%s", s, all)
				}
			}
			for _, s := range tc.hasNot {
				if strings.Contains(all, s) {
					t.Errorf("unwanted %q in:\n%s", s, all)
				}
			}
		})
	}
}

// A declared part whose src/ holds Java is not empty: a jar without its classes is a broken build.
func TestDeclaredEmptyPartWithSource(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"src/MODULE-MAP.md": emptyPartMap("empty-part: ux — kept"), "src/Foo-ux/module-include.xml": "<types/>\n",
		"src/Foo-ux/src/a/Helper.java": "package a;\nclass Helper {}\n", "Foo-ux.jar": emptyMx})
	code, out, _ := runMain(dir, "--src", "@DIR@/src", "@DIR@/Foo-ux.jar")
	if code != 1 || !strings.Contains(out, "FAIL  bytecode") || !strings.Contains(out, "stale declaration (MODULE-MAP.md:4): the part holds 1 class,") {
		t.Errorf("exit %d\n%s", code, out)
	}
}
