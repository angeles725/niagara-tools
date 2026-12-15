package quickref

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lintindex"
)

var (
	guideRef = regexp.MustCompile(`types/([A-Za-z0-9_-]+\.md):\d+`)
	// campaign is a provenance note in a lint's description ("(Campaign 8 PR12, B813)"): no part of the rule.
	campaign = regexp.MustCompile(`\s*\((Campaign|ledger)[^)]*\)`)
)

// failLints are the rows of the lint index whose exit contract can FAIL and that a guide in guides names: the
// rules a module of the kind breaks the build with. A lint that checks the kit itself (Scope: kit) is no rule of
// a module.
func failLints(rows []lintindex.Row, guides []string) []lintindex.Row {
	want := map[string]bool{}
	for _, g := range guides {
		want[g] = true
	}
	var out []lintindex.Row
	for _, r := range rows {
		if r.Kit || !strings.Contains(r.Exit, "FAIL") {
			continue
		}
		for _, m := range guideRef.FindAllStringSubmatch(r.Guide, -1) {
			if want[m[1]] {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// lintLine is `- `lint-x.sh` — <rule>`; a lint the report-module run does not call is starred.
func lintLine(r lintindex.Row) string {
	name := r.Name
	if !r.Auto {
		name += "*"
	}
	rule := strings.TrimRight(strings.Join(strings.Fields(campaign.ReplaceAllString(r.Desc, "")), " "), ". ")
	head := fmt.Sprintf("- `%s` — ", name)
	room := width - len([]rune(head))
	if i := strings.Index(rule, "; "); i > 0 && len([]rune(rule)) > room { // the first clause alone, when the whole is too long
		rule = rule[:i]
	}
	return head + clip(rule, room)
}
