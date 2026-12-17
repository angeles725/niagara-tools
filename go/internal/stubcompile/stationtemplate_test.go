package stubcompile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The station-test template holds scaffold-module's @LINK_IN_SLOTS@ placeholder where Java wants a string list.
// javac reads it filled with a real slot list, so the template's own API is what gets checked; the kit file keeps
// the placeholder, and a broken source beside it, or the same placeholder anywhere else, still fails.
func TestStationTemplatePlaceholderIsFilledOnlyInTheStagedCopy(t *testing.T) {
	t.Parallel()
	const (
		tmpl   = "templates/station-test/srcTest/test/com/x/L.java"
		broken = "templates/station-test/srcTest/test/com/x/B.java"
		other  = "templates/other/src/com/x/O.java"
		text   = "package test.com.x;\npublic class L {\n  static final String[] SLOTS = { @LINK_IN_SLOTS@ };\n" +
			"  String first() { return SLOTS[0]; }\n}\n"
	)
	r := newRepo(t)
	r.source(tmpl, text)
	code, out, errOut := r.run(nil)
	if code != ExitOK || !strings.Contains(out, "files: 1 compile in 1 groups (0 failed") {
		t.Fatalf("exit = %d, want 0 (the filled template compiles)\n%s%s", code, out, errOut)
	}
	keep := func(rel, want string) {
		t.Helper()
		if b, err := os.ReadFile(filepath.Join(r.root, kit, rel)); err != nil || string(b) != want {
			t.Errorf("%s changed: %q, %v", rel, b, err)
		}
	}
	keep(tmpl, text)

	const brokenText = "package test.com.x;\npublic class B { int x = ; }\n"
	const otherText = "package com.x;\npublic class O { String[] s = { @LINK_IN_SLOTS@ }; }\n"
	r.source(broken, brokenText)
	r.source(other, otherText)
	code, out, _ = r.run(nil)
	if code != ExitFailed || !strings.Contains(out, "FAIL file:"+kit+"/"+broken+" ("+kit+"/"+broken+":2)") ||
		!strings.Contains(out, "FAIL file:"+kit+"/"+other+" ("+kit+"/"+other+":2)") || strings.Contains(out, "/L.java") {
		t.Errorf("exit = %d, want 1 failing B.java and O.java only\n%s", code, out)
	}
	keep(tmpl, text)
	keep(broken, brokenText)
	keep(other, otherText)
}
