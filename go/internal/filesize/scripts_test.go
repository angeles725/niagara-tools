package filesize

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sdbt = "go/internal/filesize/script-debt.txt"

// runScripts checks a repository root holding the files already written under root against the script debt list.
func runScripts(t *testing.T, root, debt string) []string {
	t.Helper()
	debtPath := filepath.Join(root, ScriptDebtFileName)
	if err := os.WriteFile(debtPath, []byte("# header\n"+debt), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := CheckScripts(root, debtPath)
	if err != nil {
		t.Fatal(err)
	}
	return r.Violations
}

// scriptTree is a repository root with one small script in each measured directory, so no scan is empty.
func scriptTree(t *testing.T) string {
	root := t.TempDir()
	writeLines(t, root, "scripts/ok.sh", 10)
	writeLines(t, root, "build-n4-module-kit/toolbelt/ok.sh", 10)
	return root
}

func TestAScriptOver200LinesNeedsAnEntryInTheScriptList(t *testing.T) {
	for _, rel := range []string{"scripts/big.sh", "scripts/lib/big.sh", "build-n4-module-kit/toolbelt/big.sh", "build-n4-module-kit/toolbelt/big.js"} {
		root := scriptTree(t)
		writeLines(t, root, rel, 201)
		want(t, runScripts(t, root, ""),
			rel+": 201 lines, over 200 and not listed: split it by responsibility, or add this line to "+sdbt+":\n"+
				rel+" 201 accepted <reason>")
	}
}

func TestAScriptOf200LinesNeedsNoEntry(t *testing.T) {
	root := scriptTree(t)
	writeLines(t, root, "scripts/edge.sh", 200)
	want(t, runScripts(t, root, ""))
}

func TestAListedScriptMayShrinkButGrowsOnlyWithItsLineRaised(t *testing.T) {
	root := scriptTree(t)
	writeLines(t, root, "scripts/mid.sh", 250)
	want(t, runScripts(t, root, "scripts/mid.sh 300 legacy "+why+"\n"))
	writeLines(t, root, "scripts/mid.sh", 301)
	want(t, runScripts(t, root, "scripts/mid.sh 300 legacy "+why+"\n"),
		"scripts/mid.sh: grew from 300 to 301 lines: split it by responsibility, or raise its line in "+sdbt+" to:\n"+
			"scripts/mid.sh 301 legacy "+why)
}

func TestAListedScriptOver400LinesIsExactAndAScriptOver400CannotBeListed(t *testing.T) {
	root := scriptTree(t)
	writeLines(t, root, "scripts/huge.sh", 464)
	want(t, runScripts(t, root, "scripts/huge.sh 464 legacy "+why+"\n"))
	writeLines(t, root, "scripts/huge.sh", 465)
	want(t, runScripts(t, root, "scripts/huge.sh 464 legacy "+why+"\n"),
		"scripts/huge.sh: grew from 464 to 465 lines and is over 400: a file over 400 lines may not grow, split it by responsibility first.")
	writeLines(t, root, "scripts/new.sh", 401)
	got := runScripts(t, root, "scripts/huge.sh 465 legacy "+why+"\n")
	if len(got) != 1 || !strings.HasPrefix(got[0], "scripts/new.sh: 401 lines, over 400: a file over 400 lines cannot be listed") {
		t.Fatalf("violations = %q", got)
	}
}

func TestAListedScriptAt200OrLessOrGoneMustDeleteItsLine(t *testing.T) {
	root := scriptTree(t)
	writeLines(t, root, "scripts/small.sh", 200)
	want(t, runScripts(t, root, "scripts/gone.sh 300 legacy "+why+"\nscripts/small.sh 300 legacy "+why+"\n"),
		"scripts/gone.sh: listed but not a toolbelt or scripts file (.sh, .js) in this tree. Delete this line from "+sdbt+
			", or, if the file moved, change the path on it (same count and kind, list kept sorted):\nscripts/gone.sh 300 legacy "+why,
		"scripts/small.sh: 200 lines, no longer over 200: delete this line from "+sdbt+":\nscripts/small.sh 300 legacy "+why)
}

func TestTestsDotDirsNodeModulesAndTestdataAreNotMeasuredAsScripts(t *testing.T) {
	root := scriptTree(t)
	for _, rel := range []string{"tests/big.sh", "tests/big.bats", "scripts/other.txt", ".github/big.sh",
		"build-n4-module-kit/toolbelt/node_modules/p/big.js", "build-n4-module-kit/toolbelt/eslint/testdata/big.js",
		"build-n4-module-kit/toolbelt/.hidden/big.sh", "go/big.sh"} {
		writeLines(t, root, rel, 500)
	}
	want(t, runScripts(t, root, ""))
}

func TestAScriptScanThatFindsNothingIsAnErrorNotAPass(t *testing.T) {
	root := t.TempDir()
	debt := filepath.Join(root, ScriptDebtFileName)
	if err := os.WriteFile(debt, []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckScripts(root, debt); err == nil {
		t.Fatal("a tree with no script passed")
	}
	if _, err := CheckScripts(scriptTree(t), filepath.Join(root, "nope.txt")); err == nil {
		t.Fatal("a missing script debt file passed")
	}
}

func TestAScriptListEntryLineIsReportedWithItsOwnFile(t *testing.T) {
	root := scriptTree(t)
	got := runScripts(t, root, "scripts/b.sh 300 nonsense "+why+"\n")
	if len(got) != 1 || !strings.HasPrefix(got[0], sdbt+":2: unknown kind \"nonsense\"") {
		t.Fatalf("violations = %q", got)
	}
}

func TestUpdateScriptsLowersCountsAndDeletesLinesOfScriptsThatAreGoneOrSmall(t *testing.T) {
	root := scriptTree(t)
	writeLines(t, root, "scripts/exact.sh", 500)
	writeLines(t, root, "scripts/shrunk.sh", 480)
	writeLines(t, root, "scripts/small.sh", 150)
	debt := filepath.Join(root, ScriptDebtFileName)
	in := "# header\nscripts/exact.sh 500 legacy " + why + "\nscripts/gone.sh 300 legacy " + why + "\n" +
		"scripts/shrunk.sh 500 legacy " + why + "\nscripts/small.sh 300 legacy " + why + "\n"
	if err := os.WriteFile(debt, []byte(in), 0o644); err != nil {
		t.Fatal(err)
	}
	if changed, err := UpdateScripts(root, debt); err != nil || !changed {
		t.Fatalf("UpdateScripts = %v, %v, want a rewrite", changed, err)
	}
	out := "# header\nscripts/exact.sh 500 legacy " + why + "\nscripts/shrunk.sh 480 legacy " + why + "\n"
	if got := readFile(t, debt); got != out {
		t.Fatalf("script debt after update =\n%s\nwant\n%s", got, out)
	}
}

func TestReportOnlyCountsListBatsAndTheTwoGuidesOver200Lines(t *testing.T) {
	root := scriptTree(t)
	writeLines(t, root, "tests/big.bats", 300)
	writeLines(t, root, "tests/small.bats", 200)
	writeLines(t, root, "tests/sub/deep.bats", 900)
	writeLines(t, root, "build-n4-module-kit/BUILD-LOOP.md", 2000)
	writeLines(t, root, "build-n4-module-kit/types/logic-authoring.md", 1900)
	writeLines(t, root, "build-n4-module-kit/types/other.md", 5000)
	got := ReportOnly(root)
	want := []Measured{{"build-n4-module-kit/BUILD-LOOP.md", 2000}, {"build-n4-module-kit/types/logic-authoring.md", 1900}, {"tests/big.bats", 300}}
	if len(got) != len(want) {
		t.Fatalf("ReportOnly = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ReportOnly[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

// TestTheScriptTreeKeepsItsFilesSmall is the gate for toolbelt/ and scripts/: it measures this repository against
// script-debt.txt, and logs the report-only counts (tests/*.bats and the two guides) without failing on them.
func TestTheScriptTreeKeepsItsFilesSmall(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	debt := ScriptDebtFileName
	if changed, err := UpdateIfRequestedScripts(os.Getenv(UpdateEnv), root, debt); err != nil {
		t.Fatal(err)
	} else if changed {
		t.Logf("update mode: %s was rewritten", ScriptDebtFileName)
	}
	r, err := CheckScripts(root, debt)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range r.Violations {
		t.Error(v)
	}
	if r.Scanned == 0 {
		t.Fatal("scanned no file")
	}
	for _, m := range ReportOnly(root) {
		t.Logf("report only (no gate): %s %d lines", m.Path, m.Lines)
	}
}
