package ledgercheck

import (
	"strings"
	"testing"
)

// A ### subsection is still inside ## Versions: its rows are checked.
func TestSubsectionRowsAreChecked(t *testing.T) {
	bad := "| Pan | 1.2.1 | 2026-10-02 | lost | x | — | — | — | — | — |"
	const msg = "  LC5: status lost is not one of built, packaged, deployed, superseded, do-not-install\n"
	for name, c := range map[string]struct{ body, line string }{
		"after the first row": {ledger(good, "### 1.2.x", bad), "9"},
		"before the table":    {strings.Replace(ledger(good, bad), "## Versions\n\n", "## Versions\n### 1.2.x\n", 1), "8"},
	} {
		want := "FAIL  ledger-check  L.md:" + c.line + msg
		if code, out, errs := run(t, c.body); code != 1 || out != want || errs != "" {
			t.Errorf("%s: exit %d out %q err %q, want 1 and %q", name, code, out, errs, want)
		}
	}
}

// An escaped pipe is text of its cell, not a cell border.
func TestEscapedPipe(t *testing.T) {
	for name, row := range map[string]string{
		"inside a cell":         `| Pan | 1.2.0 | 2026-10-01 | deployed | a \| b | — | — | — | — | — |`,
		"at the end of the row": `| Pan | 1.2.0 | 2026-10-01 | deployed | x | — | — | — | — | a \|`,
	} {
		if code, out, errs := run(t, ledger(row)); code != 0 || out != "" || errs != "" {
			t.Errorf("%s: exit %d out %q err %q, want a clean ledger", name, code, out, errs)
		}
	}
}
