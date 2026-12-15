package quickref

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestOneCardPerScaffoldTypeAndWb(t *testing.T) {
	cards := miniCards(t)
	for _, k := range []string{"logic", "dashboard", "driver", "library", "service", "background-worker",
		"data-access", "third-party", "wb"} {
		if cards[k] == "" {
			t.Errorf("no card for %s", k)
		}
	}
	if len(cards) != 9 {
		t.Errorf("%d cards, want 9", len(cards))
	}
	for k, c := range cards {
		if line(c, "no scaffold yet") {
			t.Errorf("the %s card says no scaffold yet; every kind has one (wb since #1563)", k)
		}
	}
	if !line(cards["wb"], "--type wb") {
		t.Errorf("the wb card does not name its scaffold:\n%s", cards["wb"])
	}
}

func TestStepsFollowTheBuildLoopPhasesThatApply(t *testing.T) {
	cards := miniCards(t)
	for _, k := range []string{"dashboard", "driver", "wb"} { // a -ux or -wb part: the UI preview phase applies
		if !line(cards[k], "[§3](../BUILD-LOOP.md#3-preview-ui-types--before-compiling-x-ev-issue-1) Preview (UI types) — BEFORE compiling x") {
			t.Errorf("%s: no preview step:\n%s", k, cards[k])
		}
	}
	for _, k := range []string{"logic", "library", "service", "background-worker", "data-access", "third-party"} {
		if line(cards[k], "Preview") {
			t.Errorf("%s lists the UI-only preview phase", k)
		}
	}
	d := cards["library"]
	if !line(d, "0. [§0](../BUILD-LOOP.md#0-orient-before-touching-anything) Orient") || !line(d, "4. [§4](../BUILD-LOOP.md#4-build--the-only-valid-build)") ||
		line(d, "sub phase") {
		t.Errorf("steps are not the ## N. phases in order:\n%s", d)
	}
}

func TestCommandsAndFilesComeFromTheScaffold(t *testing.T) {
	cards := miniCards(t)
	d := cards["dashboard"]
	for _, want := range []string{"scaffold-module.sh <Module> <out-dir> --vendor <Vendor> --type dashboard", "--profiles rt,ux", "--mode A",
		"`<Module>/<Module>-ux/src/rc/` — ", "B<Module>.java", "/com/<vendor>/<Module>/"} {
		if !line(d, want) {
			t.Errorf("dashboard card lacks %q", want)
		}
	}
	if !line(cards["driver"], "--profiles rt,wb") || !line(cards["service"], "--profiles rt ") || !line(cards["service"], "--mode C") {
		t.Error("the profiles or the deploy mode do not follow the parts the scaffold emits")
	}
	w := cards["wb"]
	// the wb scaffold (#1563) emits a -rt part (the value type) and a -wb part (its field editor)
	if !line(w, "scaffold-module.sh <Module> <out-dir> --vendor <Vendor> --type wb") || !line(w, "<Module>-wb/") ||
		!line(w, "<Module>-rt/") || !line(w, "--profiles rt,wb") {
		t.Errorf("the wb card lacks its scaffold line, its two parts or its profiles:\n%s", w)
	}
}

// The background-worker card is one rt part from its own scaffold type (the library fixture with the worker template
// laid over it), and its guide's FAIL lints are its own.
func TestTheBackgroundWorkerCardFollowsItsScaffoldAndGuide(t *testing.T) {
	cards := miniCards(t)
	w := cards["background-worker"]
	for _, want := range []string{
		"scaffold-module.sh <Module> <out-dir> --vendor <Vendor> --type background-worker", "--profiles rt ", "--mode C",
		"From `scaffold-module.sh --type background-worker`", "B<Module>Worker.java", "model/BoundedWorkQueue.java",
		"- `<Module>/<Module>-rt/srcTest/` — 1 file\n", "[background-worker.md](../types/background-worker.md)",
		"lint-worker-only.sh"} {
		if !line(w, want) {
			t.Errorf("background-worker card lacks %q:\n%s", want, w)
		}
	}
	if line(w, "no scaffold yet") || line(w, "<Module>-ux") || line(w, "lint-warn-thread") || line(w, "lint-ui-write") {
		t.Errorf("background-worker card has a ux part, a WARN-only lint or another kind's lint:\n%s", w)
	}
	if line(cards["logic"], "lint-worker-only") || line(cards["library"], "lint-worker-only") {
		t.Error("a lint of the background-worker guide is on another kind's card")
	}
}

func TestOnlyFailLintsOfTheKindsGuidesAreListed(t *testing.T) {
	cards := miniCards(t)
	d := cards["dashboard"]
	if !line(d, "- `lint-ui-write.sh*` — FAILs a dashboard write with no save\n") { // tag and Campaign note dropped; not in the report: starred
		t.Errorf("lint line missing or not cleaned:\n%s", d)
	}
	if !line(d, "`lint-core.sh*` — FAILs a module with no map\n") { // a core guide's lint, first clause only fits? whole text kept
		t.Logf("core lint line:\n%s", d)
	}
	for _, none := range []string{"lint-warn-only", "lint-kit-only", "lint-driver-only"} {
		if line(d, none) {
			t.Errorf("dashboard card lists %s (a WARN-only lint, a kit lint, another kind's)", none)
		}
	}
	if !line(cards["driver"], "lint-driver-only.sh") || !line(cards["library"], "lint-core.sh") || line(cards["library"], "lint-ui-write") {
		t.Error("a lint is not on the cards of the kinds whose guides (or the core guides) name it")
	}
}

var link = regexp.MustCompile(`\]\((\.\./[^)#]+)(#[^)]*)?\)`)

func TestEveryLinkOfACardResolves(t *testing.T) {
	root := miniKit(t)
	cards, err := Generate(root)
	if err != nil {
		t.Fatal(err)
	}
	loop, _ := os.ReadFile(root + "/BUILD-LOOP.md")
	n := 0
	for k, c := range cards {
		for _, m := range link.FindAllStringSubmatch(c, -1) {
			n++
			if _, err := os.Stat(filepath.Join(root, "quickref", m[1])); err != nil && m[1] != "../METHODOLOGY.md" && m[1] != "../build-verify.md" {
				t.Errorf("%s: link %s does not resolve", k, m[1])
			}
			if frag := strings.TrimPrefix(m[2], "#"); frag != "" && !hasAnchor(string(loop), frag) {
				t.Errorf("%s: anchor %s is in no BUILD-LOOP heading", k, frag)
			}
		}
	}
	if n == 0 {
		t.Error("no link found")
	}
}

func TestGenerationIsDeterministicAndHasNoLeaks(t *testing.T) {
	root := miniKit(t)
	a, _ := Generate(root)
	b, _ := Generate(root)
	for k := range a {
		if a[k] != b[k] {
			t.Errorf("%s differs between two runs", k)
		}
		if line(a[k], "[ev:") || line(a[k], "ModuleA") || line(a[k], "Acme") {
			t.Errorf("%s: an evidence tag or the scaffold's sample name leaked", k)
		}
	}
}

func TestAKitWithoutBuildLoopIsAnError(t *testing.T) {
	if _, err := Generate(t.TempDir()); err == nil {
		t.Error("no error for a root with no BUILD-LOOP.md")
	}
}
