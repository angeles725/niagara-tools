package quickref

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// phaseHeading matches a top-level BUILD-LOOP phase: `## 4. Build — the ONLY valid build`.
var phaseHeading = regexp.MustCompile(`^## (\d+)\. (.+)$`)

var (
	evTag     = regexp.MustCompile(`\s*\[ev:[^\]]*\]`)
	nonAnchor = regexp.MustCompile(`[^a-z0-9 _-]`)
)

// phase is one BUILD-LOOP phase.
type phase struct {
	num    string
	title  string // as the heading says, evidence tags and backticks removed
	anchor string // the GitHub anchor of the heading
}

// anchorOf is the GitHub fragment of a heading: lower case, punctuation dropped, spaces to hyphens.
func anchorOf(heading string) string {
	return strings.ReplaceAll(nonAnchor.ReplaceAllString(strings.ToLower(heading), ""), " ", "-")
}

func hasAnchor(text, frag string) bool {
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "#") && anchorOf(strings.TrimSpace(strings.TrimLeft(l, "#"))) == frag {
			return true
		}
	}
	return false
}

// readPhases returns the phases of BUILD-LOOP.md in order.
func readPhases(kit string) ([]phase, error) {
	b, err := os.ReadFile(kit + "/BUILD-LOOP.md")
	if err != nil {
		return nil, err
	}
	var out []phase
	for _, l := range strings.Split(string(b), "\n") {
		m := phaseHeading.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		title := strings.ReplaceAll(evTag.ReplaceAllString(m[2], ""), "`", "")
		out = append(out, phase{m[1], title, anchorOf(strings.TrimSpace(strings.TrimLeft(l, "#")))})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no `## N. title` phase in %s/BUILD-LOOP.md", kit)
	}
	return out, nil
}

// stepLines are the phases that apply to a kind (ui: it has a -ux or -wb part), as list lines.
func stepLines(ps []phase, ui bool) []string {
	var out []string
	for _, p := range ps {
		if strings.Contains(p.title, uiPhase) && !ui {
			continue
		}
		out = append(out, fmt.Sprintf("%s. [§%s](../BUILD-LOOP.md#%s) %s", p.num, p.num, p.anchor, clip(p.title, 90)))
	}
	return out
}
