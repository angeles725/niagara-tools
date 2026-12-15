package quickref

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
)

const realKit = "../../../build-n4-module-kit"

var (
	once      sync.Once
	cached    map[string]string
	cachedErr error
)

// realCards generates the cards of the real kit once per test run: a generation reads the whole lint index.
func realCards() (map[string]string, error) {
	once.Do(func() { cached, cachedErr = Generate(realKit) })
	return cached, cachedErr
}

func TestOneCardPerScaffoldTypeAndWb(t *testing.T) {
	cards, err := realCards()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"logic", "dashboard", "driver", "library", "service", "wb"} {
		if cards[k] == "" {
			t.Errorf("no card for %s", k)
		}
	}
	if len(cards) != 6 {
		t.Errorf("%d cards, want 6", len(cards))
	}
	if !strings.Contains(cards["wb"], "no scaffold yet") {
		t.Errorf("wb card does not say it has no scaffold yet:\n%s", cards["wb"])
	}
	if strings.Contains(cards["dashboard"], "no scaffold yet") {
		t.Error("the dashboard card claims it has no scaffold")
	}
}

func TestCardsStayShortAndNarrow(t *testing.T) {
	cards, err := realCards()
	if err != nil {
		t.Fatal(err)
	}
	for k, c := range cards {
		lines := strings.Split(strings.TrimRight(c, "\n"), "\n")
		if len(lines) > 80 {
			t.Errorf("%s: %d lines, want 80 or fewer", k, len(lines))
		}
		for i, l := range lines {
			if utf8.RuneCountInString(l) > 120 {
				t.Errorf("%s:%d is %d characters: %s", k, i+1, utf8.RuneCountInString(l), l)
			}
		}
	}
}

func TestCardSectionsAreDerivedFromTheKit(t *testing.T) {
	cards, err := realCards()
	if err != nil {
		t.Fatal(err)
	}
	d := cards["dashboard"]
	for _, want := range []string{
		"## Steps in order", "## Commands", "## Rules that FAIL", "## Files to touch", "## Links",
		"scaffold-module.sh <Module> <out-dir> --vendor <Vendor> --type dashboard",
		"--profiles rt,ux",
		"`lint-dashboard-write-save.sh`",
		"<Module>-ux/src/rc",
		"../types/dashboard.md",
		"../BUILD-LOOP.md#",
	} {
		if !strings.Contains(d, want) {
			t.Errorf("dashboard card lacks %q", want)
		}
	}
	if strings.Contains(cards["library"], "Preview") {
		t.Error("the library card lists the UI-only preview phase")
	}
	if !strings.Contains(d, "Preview") {
		t.Error("the dashboard card lacks the preview phase")
	}
	for k, c := range cards {
		if strings.Contains(c, "[ev:") || strings.Contains(c, "ModuleA") {
			t.Errorf("%s: an evidence tag or the scaffold's sample name leaked into the card", k)
		}
	}
}

var link = regexp.MustCompile(`\]\((\.\./[^)#]+)(#[^)]*)?\)`)

func TestEveryLinkOfACardResolves(t *testing.T) {
	cards, err := realCards()
	if err != nil {
		t.Fatal(err)
	}
	loop, _ := os.ReadFile(realKit + "/BUILD-LOOP.md")
	for k, c := range cards {
		for _, m := range link.FindAllStringSubmatch(c, -1) {
			if _, err := os.Stat(filepath.Join(realKit, "quickref", m[1])); err != nil {
				t.Errorf("%s: link %s does not resolve", k, m[1])
			}
			if frag := strings.TrimPrefix(m[2], "#"); frag != "" && m[1] == "../BUILD-LOOP.md" && !hasAnchor(string(loop), frag) {
				t.Errorf("%s: anchor %s is in no BUILD-LOOP heading", k, frag)
			}
		}
	}
}

func TestGenerationIsDeterministic(t *testing.T) {
	a, err := realCards()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := realCards()
	for k := range a {
		if a[k] != b[k] {
			t.Errorf("%s differs between two runs", k)
		}
	}
}
