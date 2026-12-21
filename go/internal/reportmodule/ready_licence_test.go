package reportmodule

import (
	"strings"
	"testing"
)

// TestReadyRefusesThePlaceholderLicence: a jar whose licence entry is still the scaffold's placeholder is NOT
// READY with a FAIL licence row; with the licence text there is no licence row and the jar is READY.
func TestReadyRefusesThePlaceholderLicence(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, text, row string
		code            int
	}{
		{"placeholder", "REPLACE THIS FILE with the verbatim LICENSE text\n", "Mod-rt  FAIL  licence  " +
			"META-INF/LICENSE-gson.txt still holds the scaffold placeholder (REPLACE THIS FILE), not the library's licence text", ExitFail},
		{"licence text", "Apache License 2.0\n", "", ExitClean},
	} {
		fx := newReadyFx(t)
		jar := moduleJar("2.8.6", "4.14", "ACMESIGN", "new")
		jar["META-INF/LICENSE-gson.txt"] = tc.text
		writeJar(t, fx.jar, jar)
		code, out, errOut := fx.run(t, fullArgs(fx, "acmesigner")...)
		if got := readyRowOf(out, "licence"); got != tc.row || code != tc.code || errOut != "" ||
			strings.Contains(out, "READY TO LOAD") != (tc.code == ExitClean) {
			t.Errorf("%s: exit %d (want %d), row %q (want %q), stderr %q\n%s", tc.name, code, tc.code, got, tc.row, errOut, out)
		}
	}
}
