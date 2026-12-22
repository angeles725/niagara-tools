package retroissues

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pendingRetro / foldedRetro: kit retros whose header carries the review-status the offline gate keys on.
func retroWith(status, rows string) string {
	return "<!-- review-status: " + status + " -->\n<!-- module: kit -->\n<!-- deltas: 2 -->\n# 2026-02-01 · kit · x\n\n" +
		"## Proposed kit deltas (propose-never-apply)\n| Δ | Delta | Target file / § | Token |\n|---|---|---|---|\n" + rows
}

const (
	rowLinked    = "| Δ1 | **A linked delta.** text #41 | `toolbelt/a.sh` | t |\n"
	rowApplied   = "| Δ2 | APPLIED 2026-02-01. shipped | `toolbelt/b.sh` | t |\n"
	rowDismissed = "| Δ3 | DISMISSED 2026-02-02. not needed | `toolbelt/c.sh` | t |\n"
	rowOpen      = "| Δ4 | **A lint for the descriptor.** no issue yet | `toolbelt/lint-d.sh` | t |\n"
	rowOpenMCP   = "| Δ5 | **n4_read_slots drops a key.** no issue yet | `go/internal/mcpn4/slots.go` | t |\n"
)

// offline is an env with no denylist on the machine and no usable gh: the CI situation.
func offline(t *testing.T) *env {
	e := newEnv(t)
	e.denylist = filepath.Join(filepath.Dir(e.denylist), "absent.txt")
	e.gh.authErr, e.gh.listErr = errGH, errGH
	return e
}

func TestCheckUnlinkedFailsOnRowsWithoutAnIssueAndNeedsNeitherGHNorDenylist(t *testing.T) {
	e := offline(t)
	p := e.kitRetro("2026-02-01-alpha.md", retroWith("pending", rowLinked+rowApplied+rowDismissed+rowOpen+rowOpenMCP))
	code, out, errs := e.run("--check-unlinked", p)
	if code != 1 || errs != "" {
		t.Fatalf("exit %d, stderr %q, want 1 and no stderr:\n%s", code, errs, out)
	}
	for _, want := range []string{
		"unlinked: retro alpha Δ4: build-n4-module: A lint for the descriptor",
		"unlinked: retro alpha Δ5: mcp-n4: n4_read_slots drops a key",
		"retro-issues: 2 unlinked kit delta rows in 1 retros",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	for _, not := range []string{"Δ1", "Δ2", "Δ3", "denylist"} {
		if strings.Contains(out, not) {
			t.Errorf("%q must not appear (linked, resolved, or an online-only concern):\n%s", not, out)
		}
	}
	if len(e.gh.calls) != 0 {
		t.Errorf("--check-unlinked called gh: %q", e.gh.calls)
	}
}

func TestCheckUnlinkedPassesWhenEveryRowIsLinkedOrResolved(t *testing.T) {
	e := offline(t)
	p := e.kitRetro("2026-02-01-alpha.md", retroWith("pending", rowLinked+rowApplied+rowDismissed))
	code, out, errs := e.run("--check-unlinked", p)
	if code != 0 || errs != "" || !strings.Contains(out, "retro-issues: 0 unlinked kit delta rows in 1 retros") || strings.Contains(out, "unlinked: retro") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
	if len(e.gh.calls) != 0 {
		t.Errorf("gh called: %q", e.gh.calls)
	}
}

// The rule: `all` (or no retro at all) checks the retros whose review-status is pending, and the open-marked rows of the
// folded ones (folded_test.go); the other rows of a folded retro are history the fold audit owns. A retro named on the
// command line is checked whatever its status, with the same folded rule.
func TestCheckUnlinkedAllChecksPendingAndFoldedOpenRows(t *testing.T) {
	e := offline(t)
	e.kitRetro("2026-02-01-oldfolded.md", retroWith("folded", rowOpen))
	e.kitRetro("2026-02-02-nowpending.md", retroWith("pending", rowOpenMCP))
	e.kitRetro("2026-02-03-cleanpending.md", retroWith("pending", rowLinked))
	e.write(filepath.Join(e.kit, "retros", "INDEX.md"), "| Retro file | Module |\n|---|---|\n| x | kit |\n")
	for _, args := range [][]string{{"--check-unlinked"}, {"--check-unlinked", "all"}} {
		code, out, _ := e.run(args...)
		if code != 1 || !strings.Contains(out, "unlinked: retro nowpending Δ5") || strings.Contains(out, "oldfolded") ||
			!strings.Contains(out, "1 unlinked kit delta rows in 3 retros") {
			t.Errorf("%q: exit %d\n%s", args, code, out)
		}
	}
	code, out, _ := e.run("--check-unlinked", filepath.Join(e.kit, "retros", "2026-02-01-oldfolded.md"))
	if code != 0 || strings.Contains(out, "unlinked: retro") {
		t.Errorf("a plain row of a folded retro is history, even when the retro is named: exit %d\n%s", code, out)
	}
	e.kitRetro("2026-02-04-namedpending.md", retroWith("pending", rowOpen))
	code, out, _ = e.run("--check-unlinked", filepath.Join(e.kit, "retros", "2026-02-04-namedpending.md"))
	if code != 1 || !strings.Contains(out, "unlinked: retro namedpending Δ4") {
		t.Errorf("a retro named on the command line is checked whatever its status: exit %d\n%s", code, out)
	}
}

func TestCheckUnlinkedOnlyFoldedHistoryRetrosPasses(t *testing.T) {
	e := offline(t)
	e.kitRetro("2026-02-01-oldfolded.md", retroWith("folded", rowOpen))
	if code, out, _ := e.run("--check-unlinked", "all"); code != 0 || !strings.Contains(out, "0 unlinked kit delta rows in 1 retros") {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestCheckUnlinkedSkipsUnfilledStubRows(t *testing.T) {
	e := offline(t)
	e.kitRetro("2026-02-01-stub.md", retroWith("pending", "| Δ1 | <the change, one line> | `<kit file>` § `<exact heading>` | `[ev: corpus B<n>]` |\n"))
	code, out, _ := e.run("--check-unlinked", "all")
	if code != 0 || strings.Contains(out, "unlinked: retro") || !strings.Contains(out, "0 unlinked kit delta rows in 1 retros") {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestCheckUnlinkedUsageErrors(t *testing.T) {
	e := offline(t)
	p := e.kitRetro("2026-02-01-alpha.md", alphaRetro)
	for name, args := range map[string][]string{
		"with --apply": {"--check-unlinked", "--apply", p},
		"with --check": {"--check-unlinked", "--check"},
		"with --auto":  {"--check-unlinked", "--auto", p},
	} {
		if code, _, errs := e.run(args...); code != ExitUsage || !strings.HasPrefix(errs, "retro-issues: ") {
			t.Errorf("%s: exit %d, stderr %q, want exit 2", name, code, errs)
		}
	}
	e.kit = "" // no kit root: `all` has nothing to expand
	if code, _, errs := e.run("--check-unlinked", "all"); code != 3 || !strings.Contains(errs, "kit root") {
		t.Errorf("no kit root: exit %d, stderr %q, want 3 naming the kit root", code, errs)
	}
}

func TestCheckUnlinkedAllFailsWhenARetroFolderCannotBeListed(t *testing.T) {
	for name, breakIt := range map[string]func(*testing.T, *env){
		"missing": func(t *testing.T, e *env) {
			if err := os.Rename(filepath.Join(e.kit, "retros"), filepath.Join(e.kit, "moved")); err != nil {
				t.Fatal(err)
			}
		},
		"no permission": func(t *testing.T, e *env) { deny(t, filepath.Join(e.kit, "retros")) },
		"the sibling without permission": func(t *testing.T, e *env) {
			dir := filepath.Join(e.kit, "..", "mcp-n4-kit", "retros")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			deny(t, dir)
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := offline(t)
			breakIt(t, e)
			code, out, errs := e.run("--check-unlinked", "all")
			if code != ExitEnv || out != "" || !strings.HasPrefix(errs, "retro-issues: ") || !strings.Contains(errs, "retros") {
				t.Errorf("exit %d, stdout %q, stderr %q, want %d and the folder named", code, out, errs, ExitEnv)
			}
		})
	}
}

// deny makes path mode 000 for the test and restores it after it.
func deny(t *testing.T, path string) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root reads a mode 000 path")
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o755) })
}
