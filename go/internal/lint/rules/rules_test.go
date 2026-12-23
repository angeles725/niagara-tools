package rules

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

func TestAllUniqueIDs(t *testing.T) {
	seen := map[string]bool{}
	for _, sp := range All() {
		id := sp.ID()
		if id == "" || seen[id] || sp.Usage == "" || (len(sp.Select.Names) == 0) != (sp.Root != nil) {
			t.Errorf("bad or duplicate spec %q: %+v", id, sp)
		}
		seen[id] = true
	}
}

// TestAllRuleOrder: one walk over a file several registered rules report on prints each rule's rows
// contiguously, in registry order under --all and in the requested order for a rule list.
func TestAllRuleOrder(t *testing.T) {
	root := t.TempDir()
	src := "class A {\n  void a() { parent.set(p, v, null); Clock.schedule(this, null, x, null); }\n}\n"
	if err := os.WriteFile(filepath.Join(root, "A.java"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(root, "A.java")
	ncw := "WARN  lint-null-context-write  " + a + ":2  null-Context write: void a() { parent.set(p, v, null); Clock.schedule(this, null, x, null); }\n"
	timers := "FAIL  discarded-ticket  " + a + ":2  Clock.schedule result is discarded — assign it to a Clock.Ticket field\n" +
		"WARN  timer-ticket  " + a + ":2  schedules a Clock ticket but has no stopped() override to cancel it -- a stop and start in quick succession of the ticket's component can leave the old one beside the new one\n"
	delays := "FAIL  lint-delays     " + a + ":2  unfloored  cannot verify floor: null\n"
	main := lint.Command(All()...)
	for args, want := range map[string]string{
		"--all":                               ncw + timers + delays,
		"lint-timers,lint-null-context-write": timers + ncw,
	} {
		var o, e bytes.Buffer
		if code := main([]string{args, root}, cli.Stdio{Out: &o, Err: &e}); code != 1 || o.String() != want || e.Len() != 0 {
			t.Errorf("%s: exit %d err %q out\n%s\nwant\n%s", args, code, e.String(), o.String(), want)
		}
	}
}

// TestAllWalkError: under --all an unreadable sub-directory stops lint-timers (scan_files_or_exit: no
// rows) while lint-null-context-write, which opts out (awk_lint_run), still reports the listed files.
func TestAllWalkError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: chmod 000 does not block reads")
	}
	root := t.TempDir()
	src := "class A {\n  void a() { parent.set(p, v, null); Clock.schedule(this, null, x, null); }\n}\n"
	locked := filepath.Join(root, "locked")
	if err := os.WriteFile(filepath.Join(root, "A.java"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	a := filepath.Join(root, "A.java")
	ncw := "WARN  lint-null-context-write  " + a + ":2  null-Context write: void a() { parent.set(p, v, null); Clock.schedule(this, null, x, null); }\n"
	env := "n4lint: cannot list every file under " + root + ": find: '" + locked + "': Permission denied\n"
	var o, e bytes.Buffer
	if code := lint.Command(All()...)([]string{"--all", root}, cli.Stdio{Out: &o, Err: &e}); code != 3 || o.String() != ncw || e.String() != env {
		t.Errorf("exit %d out %q err %q, want 3, %q and %q", code, o.String(), e.String(), ncw, env)
	}
}

// TestEveryRuleFailsAnEmptyRoot: every registered rule, alone and under --all, reports a root with no
// file it selects as an ERROR row and exit 3, never a clean pass (truth audit 2026-10-22 T6), in its
// Spec.EmptyError shape when it overrides the default. A RootRule (lint-structure) is out of scope: it
// selects no file, --all leaves it out, and its empty-root contract is its own (TestRootRulesOnAnEmptyRoot).
func TestEveryRuleFailsAnEmptyRoot(t *testing.T) {
	root := t.TempDir()
	manual := filepath.Join(t.TempDir(), "manual.md")
	if err := os.WriteFile(manual, []byte("Press \"Guardar\".\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	main := lint.Command(All()...)
	var all string
	for _, sp := range All() {
		if sp.Root != nil {
			continue
		}
		args := []string{sp.ID(), root}
		if sp.FileOperand != "" { // lint-manual-labels: the manual comes before the roots
			args = []string{sp.ID(), manual, root}
		}
		if sp.EmptyOK { // LA5 (pinned by tests/lint-empty-root.bats ER5): an empty root is clean, exit 0, no row in --all
			var o, e bytes.Buffer
			if code := main(args, cli.Stdio{Out: &o, Err: &e}); code != 0 || o.Len() != 0 || e.Len() != 0 {
				t.Errorf("%s (EmptyOK): exit %d out %q err %q, want 0 and nothing", sp.ID(), code, o.String(), e.String())
			}
			continue
		}
		// a rule may keep its bash lint's own K20 row (Spec.EmptyError override); every other rule gets the default
		check, msg := sp.ID(), "no *.java sources found (wrong path or empty source tree)"
		if sp.EmptyError.Check != "" {
			check = sp.EmptyError.Check
		}
		if sp.EmptyError.Msg != "" {
			msg = sp.EmptyError.Msg
		}
		row := "ERROR  " + check + "  " + root + "  " + msg + "\n"
		if !sp.ModuleRoot && !sp.OptionalInAll && sp.FileOperand == "" { // --all runs on source roots: no module-root rule, a one-profile rule may find nothing, a file-operand rule needs its file
			all += row
		}
		var o, e bytes.Buffer
		if code := main(args, cli.Stdio{Out: &o, Err: &e}); code != 3 || o.String() != row || e.Len() != 0 {
			t.Errorf("%s: exit %d out %q err %q, want 3 and %q", sp.ID(), code, o.String(), e.String(), row)
		}
	}
	var o, e bytes.Buffer
	if code := main([]string{"--all", root}, cli.Stdio{Out: &o, Err: &e}); code != 3 || o.String() != all || e.Len() != 0 {
		t.Errorf("--all: exit %d out %q err %q, want 3 and\n%s", code, o.String(), e.String(), all)
	}
}

// TestRootRulesOnAnEmptyRoot: a RootRule fails a root that holds nothing it checks like every other rule
// fails an empty root (#351, truth audit 2026-10-22 T6): an ERROR row, no other row, exit 3. For
// lint-structure that is a root without profiles, a wrong path that the bash lint passed clean; for
// lint-write-path a root without a matrix, its own "lint-write-path  ERROR" row (report-module.sh reads it); for
// lint-module-map a root without a -rt/-ux/-wb/-se part; for lint-ntpl-manifest-deps a root with neither a build file
// nor a template; lint-vendored (EmptyOK) is clean on a root with no vendor/.
func TestRootRulesOnAnEmptyRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil { // stop the upward walk here
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "gradle.properties"), []byte("niagara_home=C:\\N\n"), 0o644); err != nil {
		t.Fatal(err) // a module-level finding the ERROR row must not be mixed with
	}
	main := lint.Command(All()...)
	var roots []string
	for _, sp := range All() {
		if sp.Root == nil {
			continue
		}
		roots = append(roots, sp.ID())
		var o, e bytes.Buffer
		code := main([]string{sp.ID(), root}, cli.Stdio{Out: &o, Err: &e})
		if sp.EmptyOK { // lint-jasmine-ux (ER5): a module without src/rc is clean, exit 0, no row
			if code != 0 || o.Len() != 0 || e.Len() != 0 {
				t.Errorf("%s (EmptyOK): exit %d out %q err %q, want 0 and nothing", sp.ID(), code, o.String(), e.String())
			}
			continue
		}
		if sp.ID() == "split-package-check" {
			// its bash contract (kept by the port): "no module" on stderr, no row, exit 3; the client
			// pre-push hook and CI template read only the exit code
			want := "split-package-check: no module (a module-include.xml / build.gradle[.kts] next to src/) under " + root + "\n"
			if code != 3 || o.Len() != 0 || e.String() != want {
				t.Errorf("%s: exit %d out %q err %q, want 3 and %q on stderr", sp.ID(), code, o.String(), e.String(), want)
			}
			continue
		}
		want := "ERROR  " + sp.ID() + "  " + root + "  " + sp.EmptyError.Msg + "\n"
		ok := sp.EmptyError.Msg != ""
		if sp.ID() == "lint-write-path" { // its own fail-closed row, the text report-module.sh greps for
			want = "lint-write-path  ERROR  " + root + "  no write-path-matrix.md found (looked in " + root + "/docs/write-path-matrix.md)\n"
			ok = true
		}
		if code != 3 || !ok || o.String() != want || e.Len() != 0 {
			t.Errorf("%s: exit %d out %q err %q, want 3 and %q", sp.ID(), code, o.String(), e.String(), want)
		}
	}
	if strings.Join(roots, " ") != "lint-structure lint-jasmine-ux split-package-check lint-write-path lint-ux-version lint-module-map lint-ntpl-manifest-deps lint-vendored lint-deprecated-api lint-migration-readiness api-inventory lint-third-party-jar lint-type-spec lint-slot-name" {
		t.Errorf("RootRules %q, want lint-structure, lint-jasmine-ux, split-package-check, lint-write-path, lint-ux-version, lint-module-map, lint-ntpl-manifest-deps, lint-vendored, lint-deprecated-api, lint-migration-readiness, api-inventory, lint-third-party-jar, lint-type-spec and lint-slot-name", roots)
	}
}
