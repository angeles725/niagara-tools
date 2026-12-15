package cisteps

import (
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

const goRoot = "../.."

// skipGlobs reads the step globs scripts/ci-local.sh skips on purpose (SKIP_RULES), so the guard shares them.
func skipGlobs(t *testing.T) []string {
	t.Helper()
	var globs []string
	for _, m := range regexp.MustCompile(`(?m)^  "([^|"]+)\|`).FindAllStringSubmatch(string(testutil.ReadBytes(t, "../../../scripts/ci-local.sh")), -1) {
		globs = append(globs, m[1])
	}
	if len(globs) == 0 {
		t.Fatal("no SKIP_RULES in scripts/ci-local.sh")
	}
	return globs
}

// TestEveryCIStepAndTreeGateHasALocalTwin is the guard: a new ci.yml run step or a Go test that reads the
// repository tree fails here until the --changed plan (gates.go) runs it or says why not. A tree reader is found only
// by a relative-path literal in a *_test.go ("../../x", filepath.Join("..", "..", "x")): a reader that locates the
// repository through runtime.Caller, os.Getwd or `git rev-parse` is not detected and needs its Gate row by hand.
func TestEveryCIStepAndTreeGateHasALocalTwin(t *testing.T) {
	steps, err := Parse("ci.yml", testutil.ReadBytes(t, "../../../.github/workflows/ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range CheckParity(steps, skipGlobs(t), goRoot) {
		t.Error(m)
	}
}

func TestParityNamesTheUnmappedStepAndWhereToAddIt(t *testing.T) {
	steps, err := Parse("w.yml", []byte(head+"      - name: brand-new-gate\n        run: echo x\n      - name: shellcheck all\n        run: shellcheck a\n"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	msgs := CheckParity(steps, nil, dir)
	got := strings.Join(msgs, "\n")
	if !strings.Contains(got, `ci.yml step "brand-new-gate" has no local twin: add a Gate`) || !strings.Contains(got, "go/internal/cisteps/gates.go") {
		t.Errorf("messages %q", msgs)
	}
	if err := os.MkdirAll(dir+"/internal/x", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir+"/internal/x/x_test.go", []byte("package x\nvar k = \"../../../docs/a.md\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(CheckParity(nil, nil, dir), "\n"); !strings.Contains(got, "package internal/x reads the repository tree in its tests and has no gate") {
		t.Errorf("unmapped tree reader: %q", got)
	}
}

func TestSelectGatesMatchesTheChangedPathsToTheirTriggers(t *testing.T) {
	names := func(paths ...string) string {
		var n []string
		for _, g := range SelectGates(paths) {
			n = append(n, g.Name)
		}
		return strings.Join(n, "|")
	}
	if got := names("build-n4-module-kit/METHODOLOGY.md"); !strings.Contains(got, "go test ./internal/cardwidth") || strings.Contains(got, "filesize") {
		t.Errorf("a kit .md: %q, want the cardwidth gate and no filesize gate", got)
	}
	if got := names("go/internal/x/x.go"); !strings.Contains(got, "go test ./internal/filesize") || strings.Contains(got, "cardwidth") {
		t.Errorf("a Go file: %q, want the filesize gate and no cardwidth gate", got)
	}
	if got := names("README.md"); !strings.Contains(got, "go test ./internal/cardwidth") {
		t.Errorf("a live card: %q", got)
	}
	if got := names("build-n4-module-kit/retros/2026-11-15-x.md", "docs/a.md"); strings.Contains(got, "cardwidth") {
		t.Errorf("a .md cardwidth does not read: %q", got)
	}
	if got := names("go/internal/batshome/batshome.go"); !strings.Contains(got, "suites the bats files feed") {
		t.Errorf("a gate package's own source: %q", got)
	}
	if got := names("scripts/notes.txt"); got != hooksCheckName+"|pr-size (WARN only: the size:exception label decides in CI)" {
		t.Errorf("an unrelated file: %q, want only the two advisories (install-hooks --check, pr-size)", got)
	}
}

// TestHooksCheckGateIsAdvisoryAndSkipsInCI: the install-hooks gate is soft (a WARN, never a failed push), runs for any
// change, and its command skips when CI is set or the tree has no installer (issue #1535).
func TestHooksCheckGateIsAdvisoryAndSkipsInCI(t *testing.T) {
	var found *Gate
	for _, g := range SelectGates([]string{"scripts/notes.txt"}) {
		if g.Name == hooksCheckName {
			found = &g
		}
	}
	if found == nil || !found.Soft || !strings.Contains(found.Cmd, "scripts/install-hooks.sh --check") || !strings.Contains(found.Cmd, `${CI:-}`) {
		t.Fatalf("the install-hooks gate is missing, hard, or does not skip in CI: %+v", found)
	}
	dir := t.TempDir()
	run := func(env ...string) (string, error) {
		cmd := exec.Command("bash", "-c", found.Cmd)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), env...)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := run("CI=true"); err != nil || out != "install-hooks: CI run, nothing to check\n" {
		t.Errorf("CI set: %q, %v", out, err)
	}
	if out, err := run("CI="); err != nil || out != "install-hooks: no scripts/install-hooks.sh in this tree\n" {
		t.Errorf("no installer: %q, %v", out, err)
	}
	testutil.WriteIn(t, dir, "scripts/install-hooks.sh", "echo 'install-hooks: core.hooksPath is unset'; exit 1\n")
	if out, err := run("CI="); err == nil || !strings.Contains(out, "core.hooksPath is unset") {
		t.Errorf("a failing check: %q, %v, want its lines and a non-zero exit", out, err)
	}
}

func TestChangedPlansGateRowsOnlyWithTheGatesFlag(t *testing.T) {
	dir, _ := gitRepo(t)
	testutil.WriteIn(t, dir, "README.md", "x\n")
	tree := filepath.Join(t.TempDir(), "tree")
	code, out, errs := runChanged(t, dir, "--tree", tree, "--gates")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d\n%s", code, errs)
	}
	want := "gate\tgo test ./internal/cardwidth\thard\tcd go && go test ./internal/cardwidth\n" +
		"gate\t" + hooksCheckName + "\tsoft\t" + hooksCheckCmd + "\n" +
		"gate\tpr-size (WARN only: the size:exception label decides in CI)\tsoft\t" + prSizeCmd + "\n"
	if out != want {
		t.Errorf("rows\n%q\nwant\n%q", out, want)
	}
	if code, out, _ := runChanged(t, dir, "--tree", tree); code != 0 || out != "" {
		t.Errorf("without --gates: exit %d, plan %q, want no rows", code, out)
	}
}

// TestAChangedSkillCardRunsTheFrontmatterGate: a changed skill/SKILL.md or skill/prompt.md replays the strict
// frontmatter parse of internal/skillfm (issue #1175), and so does a change to the parser; an ordinary .md does not.
func TestAChangedSkillCardRunsTheFrontmatterGate(t *testing.T) {
	runs := func(path string) bool {
		for _, g := range SelectGates([]string{path}) {
			for _, p := range g.Pkgs {
				if p == "internal/skillfm" {
					return true
				}
			}
		}
		return false
	}
	for _, f := range []string{"build-n4-module-kit/skill/SKILL.md", "mcp-n4-kit/skill/prompt.md", "go/internal/skillfm/skillfm.go"} {
		if !runs(f) {
			t.Errorf("%s: the skillfm gate is not planned", f)
		}
	}
	if runs("build-n4-module-kit/METHODOLOGY.md") {
		t.Error("an ordinary card plans the skillfm gate")
	}
}

// TestGateCommandsNameScriptsTheRepositoryHas: a Cmd gate that names a scripts/*.sh the repository lacks would
// skip forever in the fixtures and fail nowhere.
func TestGateCommandsNameScriptsTheRepositoryHas(t *testing.T) {
	n := 0
	for _, g := range Gates {
		if strings.ContainsAny(g.Command(), "\n\t") {
			t.Errorf("gate %q: its command is a plan row, one line without a tab", g.Name)
		}
		for _, s := range regexp.MustCompile(`scripts/[\w-]+\.sh`).FindAllString(g.Cmd, -1) {
			n++
			if _, err := os.Stat("../../../" + s); err != nil {
				t.Errorf("gate %q runs %s: %v", g.Name, s, err)
			}
		}
	}
	if n == 0 {
		t.Error("no gate Cmd names a script: the check is vacuous")
	}
}

// TestGateTriggersAreValidPathPatterns: globMatch drops path.Match's error, so a malformed trigger would never match
// and its gate would silently stop running.
func TestGateTriggersAreValidPathPatterns(t *testing.T) {
	n := 0
	for _, g := range Gates {
		for _, trig := range g.Triggers {
			for _, seg := range strings.Split(trig, "/") {
				n++
				if _, err := path.Match(seg, "x"); err != nil {
					t.Errorf("gate %q: trigger %q: segment %q: %v", g.Name, trig, seg, err)
				}
			}
		}
	}
	if n == 0 {
		t.Error("no gate has a trigger: the check is vacuous")
	}
}

// A deleted Go file leaves its line in the debt list behind: CI's file-size test fails on "listed but not a production
// Go file", so the gate runs for a delete as for an edit; a deleted file has nothing to format (issue #973 item 2).
func TestChangedPlansTheFileSizeGateForADeletedGoFile(t *testing.T) {
	dir, git := gitRepo(t)
	testutil.WriteIn(t, dir, "go/internal/x/old.go", "package x\n")
	git("add", "-A")
	git("commit", "-q", "-m", "go file")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	git("rm", "-q", "go/internal/x/old.go")
	code, out, errs := runChanged(t, dir, "--tree", filepath.Join(t.TempDir(), "tree"), "--gates")
	if want := "gate\tgo test ./internal/filesize\thard\tcd go && go test ./internal/filesize\n"; code != 0 || errs != "" ||
		!strings.Contains(out, want) || strings.Contains(out, "gofmt\t") {
		t.Errorf("exit %d, rows %q (stderr %q), want the file-size gate row and no gofmt row", code, out, errs)
	}
}

// TestChangedBatsFilesRunTheShellHygieneGate: a changed tests/*.bats or tests/lib/** file runs `bats tests/shell-hygiene.bats`
// as a hard gate, like the other bats lints (issue #1052); an unrelated change and a fixture .bats do not.
func TestChangedBatsFilesRunTheShellHygieneGate(t *testing.T) {
	has := func(paths ...string) *Gate {
		for _, g := range SelectGates(paths) {
			if g.Name == "bats tests/shell-hygiene.bats" {
				return &g
			}
		}
		return nil
	}
	for _, f := range []string{"tests/ci-local.bats", "tests/lib/ntpl-setup.bash", "tests/lib/home-lint.awk"} {
		g := has(f)
		if g == nil || g.Soft || !strings.HasSuffix(g.Command(), "bats tests/shell-hygiene.bats") {
			t.Errorf("%s: gate %+v, want the hard shell-hygiene gate", f, g)
		}
	}
	for _, f := range []string{"README.md", "scripts/notes.txt", "tests/fixtures/x/y.bats", "go/internal/x/x.go"} {
		if has(f) != nil {
			t.Errorf("%s: runs the shell-hygiene gate", f)
		}
	}
	if _, err := os.Stat("../../../tests/shell-hygiene.bats"); err != nil {
		t.Errorf("the gate runs tests/shell-hygiene.bats: %v", err)
	}
}
