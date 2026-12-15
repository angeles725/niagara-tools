package newretro

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/retroissues"
)

// recordAuto swaps autoIssues for a recorder that returns code.
func recordAuto(t *testing.T, code int) *[][]string {
	t.Helper()
	var calls [][]string
	saved := autoIssues
	t.Cleanup(func() { autoIssues = saved })
	autoIssues = func(args []string, s cli.Stdio) int {
		calls = append(calls, args)
		return code
	}
	return &calls
}

// A written retro is handed to retro-issues --auto --if-filled with the kit root, so a retro that already holds
// delta rows files them and a stub says nothing.
func TestWrittenRetroIsHandedToRetroIssuesAuto(t *testing.T) {
	calls := recordAuto(t, 0)
	root := fixture(t)
	code, out, errs := runIn(root, "kit", "slugabc")
	retro := filepath.Join(root, "retros", "2026-01-02-slugabc.md")
	want := [][]string{{"--auto", "--if-filled", "--kit-root", root, retro}}
	if code != ExitOK || !reflect.DeepEqual(*calls, want) || errs != "" || !strings.HasSuffix(out, "BUILD-STATE.src.md  retro_pending: true\n") {
		t.Errorf("exit %d, stdout %q, stderr %q, calls %q, want %q", code, out, errs, *calls, want)
	}
}

func TestNoIssuesFlagSkipsTheHandOffAnywhereInTheArguments(t *testing.T) {
	for _, args := range [][]string{
		{"kit", "slugabc", "--no-issues"},
		{"kit", "slugabc", "--no-issues", "--deltas", "2"},
		{"kit", "slugabc", "--deltas", "2", "--no-issues"},
	} {
		calls := recordAuto(t, 0)
		root := fixture(t)
		code, _, errs := runIn(root, args...)
		if code != ExitOK || len(*calls) != 0 || errs != "" {
			t.Errorf("%q: exit %d, stderr %q, calls %q", args, code, errs, *calls)
		}
		if _, ok := tree(t, root)["retros/2026-01-02-slugabc.md"]; !ok {
			t.Errorf("%q: the stub was not written", args)
		}
	}
}

func TestRefusedRunNeverHandsOffAnything(t *testing.T) {
	calls := recordAuto(t, 0)
	root := fixture(t)
	if code, _, _ := runIn(root, "kit", "abc"); code != ExitUsage {
		t.Fatalf("exit %d, want %d", code, ExitUsage)
	}
	if code, _, _ := runIn(root, "kit", "slugabc"); code != ExitOK {
		t.Fatalf("first run: exit %d", code)
	}
	*calls = nil
	if code, _, _ := runIn(root, "kit", "slugabc"); code != ExitEnv || len(*calls) != 0 {
		t.Errorf("a second run (retro exists, exit 3 not 2): exit %d, calls %q", code, *calls)
	}
}

// A hand-off that fails never un-writes the retro: new-retro still exits 0, and says what to run.
func TestFailedHandOffKeepsTheRetroAndSaysWhatToRun(t *testing.T) {
	recordAuto(t, 1)
	root := fixture(t)
	code, out, errs := runIn(root, "kit", "slugabc")
	retro := filepath.Join(root, "retros", "2026-01-02-slugabc.md")
	want := "new-retro: the retro is written; retro-issues --auto exited 1: run retro-issues.sh --apply --write-back " + retro + "\n"
	if code != ExitOK || errs != want || !strings.Contains(out, "retro    PASS") {
		t.Errorf("exit %d\nstderr %q\nwant   %q", code, errs, want)
	}
}

// The real retro-issues behind the hand-off: a stub (placeholder rows included) has nothing to file, so it says nothing
// and never reaches gh.
func TestStubWithPlaceholderRowsPrintsExactlyTheThreeRows(t *testing.T) {
	root := fixture(t)
	code, out, errs := runIn(root, "kit", "slugabc", "--deltas", "2")
	if code != ExitOK || errs != "" || strings.Count(out, "\n") != 3 {
		t.Errorf("exit %d\nstdout %q\nstderr %q: want the three PASS rows only", code, out, errs)
	}
}

func TestUnknownOptionStillRefusedWithNoIssues(t *testing.T) {
	calls := recordAuto(t, 0)
	root := fixture(t)
	code, _, errs := runIn(root, "kit", "slugabc", "--no-issues", "--bogus", "x")
	if code != ExitUsage || errs != "new-retro: unknown option: --bogus\n" || len(*calls) != 0 {
		t.Errorf("exit %d, stderr %q, calls %q", code, errs, *calls)
	}
}

// The stub's placeholder rows carry exactly the text the filer skips, so a fresh stub has nothing to file.
func TestStubRowsCarryTheTextTheFilerSkips(t *testing.T) {
	root := fixture(t)
	if code, _, errs := runIn(root, "kit", "slugabc", "--deltas", "2", "--no-issues"); code != ExitOK || errs != "" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	b := tree(t, root)["retros/2026-01-02-slugabc.md"]
	for _, row := range []string{"| Δ1 | " + retroissues.PlaceholderDelta + " | ", "| Δ2 | " + retroissues.PlaceholderDelta + " | "} {
		if !strings.Contains(b, row) {
			t.Errorf("the stub lacks the row %q:\n%s", row, b)
		}
	}
}
