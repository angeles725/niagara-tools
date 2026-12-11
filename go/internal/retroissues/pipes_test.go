package retroissues

import (
	"strings"
	"testing"
)

const (
	rowCodePipe = "| Δ1 | **Open alarms by the documented query.** Use `alarm:|bql:select * from openAlarms` (or `getOpenAlarms()`) | `toolbelt/x.sh` | t |\n"
	rowEscaped  = "| Δ2 | **The or-assign operator.** Spell it `\\|\\|=` in a table, not a \\| b | `toolbelt/y.sh` | t |\n"
)

// A pipe in a code span or escaped as \| stays in the delta text: the issue title and body carry it whole, and the
// number written back lands at the end of the delta cell.
func TestPipesInTheDeltaTextReachTheIssueAndTheWriteBackLandsAfterThem(t *testing.T) {
	e := newEnv(t)
	p := e.kitRetro("2026-02-01-alpha.md", retroWith("pending", rowCodePipe+rowEscaped))
	code, out, errs := e.run("--apply", "--write-back", p)
	if code != 0 || errs != "" {
		t.Fatalf("exit %d\nout %q\nerr %q", code, out, errs)
	}
	var creates []string
	for i, c := range e.gh.calls {
		if strings.HasPrefix(c, "issue create") {
			creates = append(creates, c+"\n"+e.gh.stdins[i])
		}
	}
	if len(creates) != 2 {
		t.Fatalf("creates = %d: %q", len(creates), e.gh.calls)
	}
	for _, want := range []string{
		"Use `alarm:|bql:select * from openAlarms` (or `getOpenAlarms()`)\n\n**Target:** `toolbelt/x.sh`",
		"Spell it `||=` in a table, not a | b\n\n**Target:** `toolbelt/y.sh`",
	} {
		if !strings.Contains(strings.Join(creates, "\n"), want) {
			t.Errorf("issue body lacks %q:\n%s", want, strings.Join(creates, "\n====\n"))
		}
	}
	if !strings.Contains(out, "create: build-n4-module: Open alarms by the documented query\n") {
		t.Errorf("title:\n%s", out)
	}
	text := e.read(p)
	for _, want := range []string{
		"Use `alarm:|bql:select * from openAlarms` (or `getOpenAlarms()`) #101 | `toolbelt/x.sh` | t |\n",
		"Spell it `\\|\\|=` in a table, not a \\| b #102 | `toolbelt/y.sh` | t |\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("write-back lacks %q:\n%s", want, text)
		}
	}
	if rerun, rout, _ := e.run(p); rerun != 0 || !strings.Contains(rout, "tracked #101: retro alpha Δ1") || !strings.Contains(rout, "0 to create, 0 exist") {
		t.Errorf("a rerun must see both rows tracked: exit %d\n%s", rerun, rout)
	}
}
