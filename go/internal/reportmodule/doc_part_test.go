package reportmodule

import (
	"strings"
	"testing"
)

// TestDocPartIsNoEnvFault (retro wymx-planta3-module Δ1): the help part of a --with-doc scaffold holds pages and
// no Java or rc, so every source lint answered `no files to scan (K20)` (exit 3) and the report ended
// INCOMPLETE (environment) on a clean module. A -doc artifact now gets one SKIP row for the source lints and no
// ERROR row; the code parts are judged as before.
func TestDocPartIsNoEnvFault(t *testing.T) {
	if testing.Short() {
		t.Skip("runs toolbelt members as subprocesses")
	}
	root := moduleTree(t, map[string]string{
		"A-rt/A-rt.gradle.kts":         "",
		"A-rt/src/a/A.java":            "package a;\nclass A {}\n",
		"A-doc/A-doc.gradle.kts":       "",
		"A-doc/src/doc/index.html":     "<html></html>\n",
		"A-doc/src/doc/toc.xml":        "<toc/>\n",
		"A-doc/module-include.xml":     "<types/>\n",
		"A-doc/module-permissions.xml": "<permissions/>\n",
	})
	code, out := realMembers(t, root, "lint-delays", "lint-no-system-out")
	const note = "A-doc  SKIP  source-lints  doc part (help pages only): the Java, rc and schema lints do not apply\n"
	if strings.Contains(out, "A-doc  ERROR") || !strings.Contains(out, note) || strings.Count(out, "A-doc  SKIP  source-lints") != 1 ||
		!strings.Contains(out, "A-rt  PASS  lint-no-system-out  clean") || code == ExitEnv {
		t.Errorf("exit %d, want no A-doc ERROR row, one source-lints SKIP row, A-rt judged, and not %d:\n%s", code, ExitEnv, out)
	}
}

// TestDocPartRowsAreOnlyTheNote: the members a -doc part keeps (verify-module, the lexicon lints) are the only rows
// besides the note: no row of any source lint is added for it.
func TestDocPartRowsAreOnlyTheNote(t *testing.T) {
	if testing.Short() {
		t.Skip("runs toolbelt members as subprocesses")
	}
	root := moduleTree(t, map[string]string{
		"A-doc/A-doc.gradle.kts":   "",
		"A-doc/src/doc/index.html": "<html></html>\n",
	})
	_, out := realMembers(t, root, "lint-delays")
	for _, ln := range strings.Split(out, "\n") {
		if !strings.HasPrefix(ln, "A-doc  ") {
			continue
		}
		if f := strings.Fields(ln); len(f) < 3 || f[2] != "source-lints" && f[2] != "verify-module" && !strings.HasPrefix(f[2], "lint-lexicon-") {
			t.Errorf("an unexpected A-doc row: %q\n%s", ln, out)
		}
	}
}
