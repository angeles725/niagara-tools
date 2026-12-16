package lintindex

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lintheader"
)

// The Guide and Doc columns and the --check-guides gate: a lint that checks module code is named in the
// types/*.md guide that holds its rule; a lint that checks the kit itself declares `# Scope: kit` in its header.

// docWindow is how many lines either side of a guide line that names a lint may hold its citation.
const docWindow = 6

// Guide is one types/*.md guide: Name is its kit-relative path (types/x.md), Text its content.
type Guide struct{ Name, Text string }

var (
	// A citation of the official help: the evidence tag, a path into the niagara-help tree, or a devguide page
	// (`devguide execution.txt`, `devguide 4.15.6.20 `control.txt:28``, `devguide-clean/execution.txt`).
	docCite = regexp.MustCompile(`\[CERT-doc|niagara-help/|` +
		"devguide(?:-clean/|[ ]+(?:[0-9][0-9.]*[ ]+)?)`?[A-Za-z0-9_/-]+\\.txt")
	// `# Scope: kit` (alone or followed by a dash and a sentence): the lint checks the kit, not module code.
	kitScope = regexp.MustCompile(`^#[[:space:]]*Scope:[[:space:]]*kit($|[^A-Za-z0-9_-])`)
)

// ReadGuides reads every types/*.md of the kit root, in name order. A root with no types/ has none.
func ReadGuides(root string) ([]Guide, error) {
	paths, err := filepath.Glob(filepath.Join(root, "types", "*.md"))
	if err != nil {
		return nil, err
	}
	var out []Guide
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		out = append(out, Guide{"types/" + filepath.Base(p), string(b)})
	}
	return out, nil
}

// GuideRefs returns the `types/<guide>.md:<line>` of every line of guides that names script (its base
// name, with or without .sh, not as part of a longer lint name or a longer word), and the line of the
// nearest citation of the official help (`[CERT-doc`, a `niagara-help/` path or a devguide page) within docWindow
// lines of each, both in guide order and without repeats.
func GuideRefs(guides []Guide, script string) (guide, doc []string) {
	literal := strings.TrimSuffix(script, ".sh")
	name := regexp.QuoteMeta(literal)
	named := regexp.MustCompile(`(^|[^A-Za-z0-9_-])` + name + `(\.sh)?($|[^A-Za-z0-9_-])`)
	// Filter by literal bytes unless regexp could match malformed UTF-8 as U+FFFD.
	prefilter := !strings.ContainsRune(literal, '\uFFFD')
	for _, g := range guides {
		if prefilter && !strings.Contains(g.Text, literal) {
			continue
		}
		lines := strings.Split(g.Text, "\n")
		seen := map[int]bool{}
		for i, line := range lines {
			if (prefilter && !strings.Contains(line, literal)) || !named.MatchString(line) {
				continue
			}
			guide = append(guide, fmt.Sprintf("%s:%d", g.Name, i+1))
			if c := nearestCite(lines, i); c >= 0 && !seen[c] {
				seen[c] = true
				doc = append(doc, fmt.Sprintf("%s:%d", g.Name, c+1))
			}
		}
	}
	return guide, doc
}

// nearestCite is the index of the line within docWindow of lines[at] that cites the official help (the
// earlier one on a tie), or -1.
func nearestCite(lines []string, at int) int {
	for d := 0; d <= docWindow; d++ {
		for _, i := range []int{at - d, at + d} {
			if i >= 0 && i < len(lines) && docCite.MatchString(lines[i]) {
				return i
			}
		}
	}
	return -1
}

// KitScope reports whether the header of a lint script (its text) declares `# Scope: kit`.
func KitScope(text string) bool {
	for _, line := range lintheader.Lines(text) {
		if kitScope.MatchString(line) {
			return true
		}
	}
	return false
}

// CheckGuides writes to diag one line per lint that no guide names and whose header does not declare
// `# Scope: kit`, and returns how many lints are named, how many are kit-scope without a guide, and how many
// are neither.
func CheckGuides(rows []Row, diag io.Writer) (named, kit, bad int) {
	sorted := append([]Row(nil), rows...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	for _, r := range sorted {
		switch {
		case r.Guide != "":
			named++
		case r.Kit:
			kit++
		default:
			bad++
			fmt.Fprintf(diag, "gen-lint-index: %s: named by no types/*.md guide (name it in the guide section of its rule, "+
				"or declare \"# Scope: kit\" in its header)\n", r.Name)
		}
	}
	return named, kit, bad
}

var (
	// A line that calls a check proposed, a candidate or not yet there; a line that says it is implemented or
	// shipped is a status note, not a stale claim.
	staleWord = regexp.MustCompile(`(?i)\b(proposed|candidate|not yet)\b`)
	doneWord  = regexp.MustCompile(`(?i)\b(implemented|shipped)\b`)
	// A lint named as lint-<name>[.sh], or a bare `<name>` in a code span.
	lintToken = regexp.MustCompile(`(?:^|[^A-Za-z0-9_-])(lint-[a-z0-9]+(?:-[a-z0-9]+)*(?:\.sh)?)`)
	bareToken = regexp.MustCompile("`([a-z][a-z0-9]*(?:-[a-z0-9]+)*)`")
)

// StaleProposed returns one message per guide line that calls a check proposed, a candidate or "not yet" while
// a toolbelt/lint-<same name>.sh exists (lints are the lint script names, lint-*.sh). A line is judged by its own
// words and names; a line that ends with ":" and says so also covers the list lines (`- ` or `* `) right below it
// up to the first blank line, so a "Proposed lint checks:" heading is stale when an item under it is shipped.
// A line that says implemented or shipped is skipped. Messages are in guide and line order.
func StaleProposed(guides []Guide, lints []string) []string {
	exists := map[string]bool{}
	for _, l := range lints {
		exists[l] = true
	}
	var out []string
	for _, g := range guides {
		lines := strings.Split(g.Text, "\n")
		for i, line := range lines {
			if !staleWord.MatchString(line) || doneWord.MatchString(line) {
				continue
			}
			scope := []int{i}
			if strings.HasSuffix(strings.TrimSpace(line), ":") {
				for j := i + 1; j < len(lines); j++ {
					t := strings.TrimSpace(lines[j])
					if !strings.HasPrefix(t, "- ") && !strings.HasPrefix(t, "* ") {
						break
					}
					scope = append(scope, j)
				}
			}
			for _, at := range scope {
				for _, tok := range shippedTokens(lines[at], exists) {
					out = append(out, fmt.Sprintf("%s:%d: `%s` is called proposed, candidate or not yet, but toolbelt/lint-%s.sh exists",
						g.Name, at+1, tok, strings.TrimSuffix(strings.TrimPrefix(tok, "lint-"), ".sh")))
				}
			}
		}
	}
	return dedupe(out)
}

// shippedTokens are the names on line, in order, that are an existing lint script: `lint-x[.sh]` or a bare `x`.
func shippedTokens(line string, exists map[string]bool) []string {
	var toks []string
	for _, m := range lintToken.FindAllStringSubmatch(line, -1) {
		if exists[strings.TrimSuffix(m[1], ".sh")+".sh"] {
			toks = append(toks, m[1])
		}
	}
	for _, m := range bareToken.FindAllStringSubmatch(line, -1) {
		if exists["lint-"+m[1]+".sh"] {
			toks = append(toks, m[1])
		}
	}
	return toks
}

// dedupe drops repeated messages, keeping the first of each (a line reached by a heading and by its own words).
func dedupe(msgs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range msgs {
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	return out
}
