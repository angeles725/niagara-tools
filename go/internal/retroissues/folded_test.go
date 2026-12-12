package retroissues

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A folded retro is history: only the rows marked OPEN, DEFERRED or PARTLY APPLIED are still open and get filed.
const (
	rowHistory  = "| Δ1 | **A history row.** shipped long ago, no mark | `toolbelt/a.sh` | t |\n"
	rowFOpen    = "| Δ2 | OPEN. `golden.Runner` has no re-record mode | `toolbelt/lint-d.sh` | t |\n"
	rowFDefer   = "| Δ3 | **DEFERRED 2026-11-23 (needs a station).** the BOX encoding | `toolbelt/b.sh` | t |\n"
	rowFPartly  = "| Δ4 | PARTLY APPLIED 2026-11-17. a check on `a|b` is left | `toolbelt/c.sh` | t |\n"
	rowFLinked  = "| Δ5 | OPEN. already has an issue #77 | `toolbelt/d.sh` | t |\n"
	rowFApplied = "| Δ6 | APPLIED 2026-11-17. done | `toolbelt/e.sh` | t |\n"
)

func TestFoldedRetroFilesOnlyOpenMarkedRowsAndCountsHistory(t *testing.T) {
	e := newEnv(t)
	p := e.kitRetro("2026-02-01-old.md", retroWith("folded", rowHistory+rowFOpen+rowFDefer+rowFPartly+rowFLinked+rowFApplied))
	code, out, errs := e.run(p)
	if code != 0 || errs != "" {
		t.Fatalf("exit %d, stderr %q\n%s", code, errs, out)
	}
	for _, want := range []string{"retro old Δ2", "retro old Δ3", "retro old Δ4", "1 tracked", "2 skipped (history)"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	for _, not := range []string{"Δ1", "Δ6"} {
		if strings.Contains(out, "retro old "+not) {
			t.Errorf("%s must not be filed or named:\n%s", not, out)
		}
	}
	if !strings.Contains(out, "3 to create") {
		t.Errorf("want 3 to create (Δ2, Δ3, Δ4); the plain and the APPLIED rows are history:\n%s", out)
	}
	if n := e.gh.called("issue create"); n != 0 {
		t.Errorf("a dry run created %d issues", n)
	}
}

func TestPendingRetroIsUnchangedByTheFoldedRule(t *testing.T) {
	e := newEnv(t)
	p := e.kitRetro("2026-02-01-now.md", retroWith("pending", rowHistory+rowFOpen))
	code, out, _ := e.run(p)
	if code != 0 || !strings.Contains(out, "2 to create") || strings.Contains(out, "skipped (history)") {
		t.Errorf("a pending retro files every undone row and never prints a history count: exit %d\n%s", code, out)
	}
	p = e.kitRetro("2026-02-02-nostatus.md", strings.TrimPrefix(retroWith("pending", rowHistory), "<!-- review-status: pending -->\n"))
	if code, out, _ := e.run(p); code != 0 || !strings.Contains(out, "1 to create") || strings.Contains(out, "skipped (history)") {
		t.Errorf("a retro with no status behaves as pending: exit %d\n%s", code, out)
	}
}

func TestFoldedRetroNamedOnTheCommandLineNeverFilesHistory(t *testing.T) {
	e := newEnv(t)
	p := e.kitRetro("2026-02-01-old.md", retroWith("folded", rowHistory))
	code, out, _ := e.run(p)
	if code != 0 || !strings.Contains(out, "0 to create") || !strings.Contains(out, "1 skipped (history)") {
		t.Errorf("exit %d\n%s", code, out)
	}
	if code, out, _ := e.run("--auto", "--if-filled", p); code != 0 || out != "" {
		t.Errorf("--auto --if-filled on a history-only retro is silent: exit %d, %q", code, out)
	}
}

func TestWriteBackOnAnOpenRowWithCodeSpanPipes(t *testing.T) {
	e := newEnv(t)
	p := e.kitRetro("2026-02-01-old.md", retroWith("folded", rowHistory+rowFPartly))
	if code, out, errs := e.run("--apply", "--write-back", p); code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, out, errs)
	}
	got := e.read(p)
	want := "| Δ4 | PARTLY APPLIED 2026-11-17. a check on `a|b` is left #101 | `toolbelt/c.sh` | t |"
	if !strings.Contains(got, want) {
		t.Errorf("the #N goes at the end of the delta cell, code span intact; want %q in:\n%s", want, got)
	}
	if !strings.Contains(got, rowHistory) {
		t.Errorf("the history row changed:\n%s", got)
	}
	if code, out, _ := e.run("--check-unlinked", p); code != 0 || !strings.Contains(out, "0 unlinked") {
		t.Errorf("after write-back the row is linked: exit %d\n%s", code, out)
	}
}

func TestCheckUnlinkedAllReportsAnOpenRowOfAFoldedRetro(t *testing.T) {
	e := offline(t)
	e.kitRetro("2026-02-01-old.md", retroWith("folded", rowHistory+rowFOpen+rowFDefer+rowFPartly+rowFLinked+rowFApplied))
	code, out, errs := e.run("--check-unlinked", "all")
	if code != 1 || errs != "" {
		t.Fatalf("exit %d, stderr %q\n%s", code, errs, out)
	}
	for _, want := range []string{"unlinked: retro old Δ2: ", "unlinked: retro old Δ3: ", "unlinked: retro old Δ4: ", "3 unlinked kit delta rows in 1 retros"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	for _, not := range []string{"Δ1", "Δ5", "Δ6"} {
		if strings.Contains(out, not) {
			t.Errorf("%s must not be reported:\n%s", not, out)
		}
	}
	if len(e.gh.calls) != 0 {
		t.Errorf("gh called: %q", e.gh.calls)
	}
}

func TestCheckUnlinkedAllPassesWhenEveryOpenRowOfAFoldedRetroHasAnIssue(t *testing.T) {
	e := offline(t)
	e.kitRetro("2026-02-01-old.md", retroWith("folded", rowHistory+rowFLinked+rowFApplied))
	if code, out, _ := e.run("--check-unlinked", "all"); code != 0 || !strings.Contains(out, "0 unlinked kit delta rows in 1 retros") {
		t.Errorf("exit %d\n%s", code, out)
	}
}

// The mcp-n4 kit keeps its retros in <repo>/mcp-n4-kit/retros, next to the build-n4-module kit: kit names, no alias,
// mcp-n4 by default.
func TestMCPKitRetrosAreCheckedFiledAndNeedNoAlias(t *testing.T) {
	e := offline(t)
	mcp := filepath.Join(filepath.Dir(e.kit), "mcp-n4-kit", "retros")
	if err := os.MkdirAll(mcp, 0o755); err != nil {
		t.Fatal(err)
	}
	e.write(filepath.Join(mcp, "INDEX.md"), "| Retro file |\n|---|\n")
	p := e.write(filepath.Join(mcp, "2026-02-01-mcpold.md"), retroWith("folded", rowHistory+
		"| Δ2 | **DEFERRED 2026-11-23 (needs a station).** a plain row with no area word | `x/y` | t |\n"))
	code, out, errs := e.run("--check-unlinked", "all")
	if code != 1 || errs != "" || !strings.Contains(out, "unlinked: retro mcpold Δ2: mcp-n4: ") ||
		!strings.Contains(out, "1 unlinked kit delta rows in 1 retros") {
		t.Fatalf("exit %d, stderr %q\n%s", code, errs, out)
	}
	e.gh.authErr, e.gh.listErr = nil, nil
	code, out, errs = e.run(p)
	if code != 0 || errs != "" || !strings.Contains(out, "create: mcp-n4: ") || !strings.Contains(out, "retro mcpold Δ2") || !strings.Contains(out, "1 skipped (history)") {
		t.Errorf("an mcp-n4-kit retro needs no alias: exit %d, stderr %q\n%s", code, errs, out)
	}
}
