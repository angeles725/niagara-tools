package readtools_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// The README's table "Spy pages by question" (#1279) names the pages a caller may pass to
// n4_spy_page. Every path of it must be one CleanPath lets through, and the groups its notes name as
// state-changing must be refused, so the table cannot send a caller to a path the tool rejects (or
// invite one it must reject).

const (
	readmePath = "../../../../mcp-n4-kit/README.md" // readtools is a gated reader of mcp-n4-kit (cisteps)
	spyRoute   = "nav/localhost/station"            // what "P" stands for in the table
)

var (
	readmeSpan        = regexp.MustCompile("`([^`]+)`")
	readmePlaceholder = regexp.MustCompile(`<[^>]+>`)
)

// tablePaths is the paths of the Path column of the table, as a caller would pass them: "P" is the
// station route and a <placeholder> is a plain name. A relative form (".../x") and a path with a
// "..." in it name a family of pages, not one, and are left out.
func tablePaths(t *testing.T) (rows int, paths []string) {
	t.Helper()
	data, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatal(err)
	}
	_, after, found := strings.Cut(string(data), "### Spy pages by question\n")
	if !found {
		t.Fatal("the README has no section 'Spy pages by question'")
	}
	section, _, _ := strings.Cut(after, "\n### ")
	for _, line := range strings.Split(section, "\n") {
		cells := strings.Split(line, "|")
		if len(cells) != 7 || strings.TrimSpace(cells[1]) == "#" || !regexp.MustCompile(`^\s*\d+\s*$`).MatchString(cells[1]) {
			continue
		}
		rows++
		for _, m := range readmeSpan.FindAllStringSubmatch(cells[3], -1) {
			p := m[1]
			if strings.Contains(p, "...") {
				continue
			}
			if p == "P" || strings.HasPrefix(p, "P/") {
				p = spyRoute + p[1:]
			}
			paths = append(paths, readmePlaceholder.ReplaceAllString(p, "X"))
		}
	}
	return rows, paths
}

func TestEveryPathOfTheReadmeSpyTableIsOneTheToolReads(t *testing.T) {
	rows, paths := tablePaths(t)
	if rows != 29 {
		t.Errorf("the table has %d rows, want the 29 of block 1484", rows)
	}
	if len(paths) < rows {
		t.Errorf("only %d paths parsed from %d rows", len(paths), rows)
	}
	for _, p := range paths {
		if got, err := spy.CleanPath(p); err != nil || got != p {
			t.Errorf("spy.CleanPath(%q) = %q, %v: the README sends a caller to a path the tool refuses", p, got, err)
		}
	}
}

func TestTheStateChangingPagesBesideTheTableAreRefusedAndNamed(t *testing.T) {
	data, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(strings.Fields(string(data)), " ")
	for _, named := range []string{"logSetup/<LEVEL>", "resetHogs", "resetPeakScanTime"} {
		if !strings.Contains(text, "`"+named+"`") {
			t.Errorf("the README notes do not name %s as a state-changing page", named)
		}
	}
	for _, p := range []string{"logSetup/INFO", "logSetup/FINE-com.x.Log", "logSetup/DEFAULT",
		"sysManagers/engineManager/resetHogs", "sysManagers/engineManager/resetPeakScanTime"} {
		if got, err := spy.CleanPath(p); err == nil || got != "" {
			t.Errorf("spy.CleanPath(%q) = %q, %v: a state-changing page must be refused", p, got, err)
		}
	}
	// the readable page beside each group stays readable, as the table says
	for _, p := range []string{"logSetup", "sysManagers/engineManager", "sysManagers/engineManager/hogs"} {
		if _, err := spy.CleanPath(p); err != nil {
			t.Errorf("spy.CleanPath(%q): %v", p, err)
		}
	}
}
