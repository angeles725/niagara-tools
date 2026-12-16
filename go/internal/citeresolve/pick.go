package citeresolve

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/citeparse"
)

// maxCandidates is how many files an AMBIGUOUS detail lists before it counts the rest.
const maxCandidates = 4

// pick resolves p against what lookup found: one logical file is checked copy by copy; several are
// AMBIGUOUS, listed, never a guess; none is missing.
func (e *Engine) pick(p citeparse.Pointer, groups []group, what string, missing Result) Result {
	switch len(groups) {
	case 0:
		return missing
	case 1:
		return e.hitCopies(p, groups[0].copies)
	}
	var names []string
	for i, g := range groups {
		if i == maxCandidates {
			names = append(names, fmt.Sprintf("+%d more", len(groups)-i))
			break
		}
		names = append(names, e.short(g.copies[0]))
	}
	return Result{Status: Ambiguous, Detail: fmt.Sprintf("%d files match %s: %s", len(groups), what, strings.Join(names, ", "))}
}

// hitCopies checks p against each copy of one file and returns the first that holds every locator,
// naming the copy read; when none does, the first copy's failure, naming the copies checked.
func (e *Engine) hitCopies(p citeparse.Pointer, copies []string) Result {
	var first Result
	for i, c := range copies {
		r := e.hit(p, c)
		if r.Status == Resolved || r.Status == ToolError {
			r.Detail = strings.TrimSpace(r.Detail + " [read " + e.short(c) + "]")
			return r
		}
		if i == 0 {
			first = r
		}
	}
	if len(copies) > 1 {
		names := make([]string, len(copies))
		for i, c := range copies {
			names[i] = e.short(c)
		}
		first.Detail += fmt.Sprintf(" [%d copies checked: %s]", len(copies), strings.Join(names, ", "))
	}
	return first
}

// short names path relative to the research tree, the parent of the client trees, or the repository.
func (e *Engine) short(path string) string {
	for _, base := range []string{e.roots.Research, filepath.Dir(e.roots.Clients), e.roots.Repo} {
		if rel, err := filepath.Rel(base, path); err == nil && !strings.HasPrefix(rel, "..") {
			return rel
		}
	}
	return path
}
