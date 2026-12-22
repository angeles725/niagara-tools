package lint

import (
	"sort"
	"strings"
)

// union selects what any walking spec (every spec but a RootRule) selects and prunes what every walking
// spec prunes; walks reports whether there is a walking spec at all.
func union(specs []Spec) (u Selection, walks bool) {
	count := map[string]int{}
	n := 0
	for _, sp := range specs {
		if sp.Root != nil {
			continue
		}
		n++
		u.Names = append(u.Names, sp.Select.Names...)
		for _, d := range sp.Select.Prune {
			count[d]++
		}
	}
	for d, c := range count {
		if c == n {
			u.Prune = append(u.Prune, d)
		}
	}
	sort.Strings(u.Prune)
	return u, n > 0
}

// selectsAny reports whether sel selects any of the listed files under root (read or not, as the
// bash lints count their file list).
func selectsAny(sel Selection, root string, files []string) bool {
	for _, p := range files {
		if sel.keeps(root, p) {
			return true
		}
	}
	return false
}

func baseName(p string) string { return p[strings.LastIndexByte(p, '/')+1:] }

// prunedFor reports whether a directory between root and file p is one sel prunes.
func prunedFor(sel Selection, root, p string) bool {
	if len(sel.Prune) == 0 && len(sel.PrunePaths) == 0 {
		return false
	}
	base := strings.TrimSuffix(root, "/") + "/"
	rel := strings.TrimPrefix(p, base)
	dirs := strings.Split(rel, "/")
	full := p[:len(p)-len(rel)]
	for _, d := range dirs[:len(dirs)-1] {
		full += d
		if d != "" && sel.prunes(d, full) {
			return true
		}
		full += "/"
	}
	return false
}

// shortScanError reports that every walking spec selecting file p words its read error as awk_lint_each did.
func shortScanError(specs []Spec, root, p string) bool {
	any := false
	for _, sp := range specs {
		if sp.Root != nil || !sp.Select.keeps(root, p) {
			continue
		}
		if !sp.ShortScanError {
			return false
		}
		any = true
	}
	return any
}
