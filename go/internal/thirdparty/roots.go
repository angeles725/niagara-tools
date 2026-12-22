// Package thirdparty finds the third-party roots of a dashboard's rc directory (src/rc): the directories that
// hold another project's code outside rc/vendor (issue #1354). A 3D app that keeps three.js under
// rc/app/lib/three/ with its LICENSE would otherwise fail ESLint once per upstream style rule and escape the ES
// floor and the known-defects checks, which read rc/vendor only. report-module, lint-vendor-floor and
// lint-vendored share this one definition.
//
// A root is a directory below rc, outside vendor/, ext/ and dot entries, that either holds a licence file of its
// own (LICENSE, LICENCE, COPYING or NOTICE, any extension) or is named by a `vendored-root: <path>` line of
// rc/vendor/THIRD-PARTY.md (declared.go) or the module's vendored_roots field (state.go).
// The rc root itself is the module's own and never a root; the
// outermost root wins and is not entered; a path with a glob character is left out because ESLint would read
// it as a pattern.
package thirdparty

import (
	"os"
	"path"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// LicenceFile reports whether a file name is a licence file of another project: LICENSE, LICENCE, COPYING or
// NOTICE, with any extension or suffix after it (LICENSE.md, LICENSE-MIT, COPYING.txt), in any letter case.
func LicenceFile(name string) bool {
	up := strings.ToUpper(name)
	n := licencePrefixLen(up)
	return n > 0 && (len(up) == n || strings.ContainsRune(".-_", rune(up[n])))
}

// LicenceNote is the ledger's broader LICENSE* rule. For example, licenses.js
// is a note, but not a LicenceFile that would make its directory a root.
func LicenceNote(name string) bool {
	return licencePrefixLen(strings.ToUpper(name)) > 0
}

func licencePrefixLen(up string) int {
	for _, p := range []string{"LICENSE", "LICENCE", "COPYING", "NOTICE"} {
		if strings.HasPrefix(up, p) {
			return len(p)
		}
	}
	return 0
}

// globMeta are the bytes of a path that an --ignore-pattern would read as a glob; such a root is not listed.
const globMeta = `*?[]{}()!\`

// Roots are the third-party roots below rc: slash paths relative to rc, sorted, none inside another.
func Roots(rc string) []string {
	roots, _ := find(rc)
	return roots
}

// unread is a directory below rc that could not be listed, so no one knows whether it holds a library.
type unread struct {
	rel string
	err *lint.WalkError
}

func find(rc string) ([]string, []unread) {
	licenced, faults := licenceRoots(rc)
	roots := append(licenced, declaredRoots(rc)...)
	roots = append(roots, stateRoots(rc)...)
	sort.Strings(roots)
	// A sibling such as lib-addon sorts between lib and lib/js. Check all ancestors,
	// not just the preceding root, without scanning the entire result for every path.
	seen := make(map[string]bool, len(roots))
	var out []string
nextRoot:
	for _, r := range roots {
		for dir := r; dir != "."; dir = path.Dir(dir) {
			if seen[dir] {
				continue nextRoot
			}
		}
		seen[r] = true
		out = append(out, r)
	}
	return out, faults
}

// Below reports whether path (relative to the same top as the roots) is one of the roots or lies under one.
func Below(roots []string, path string) bool {
	for _, r := range roots {
		if path == r || strings.HasPrefix(path, r+"/") {
			return true
		}
	}
	return false
}

// skipped reports whether a directory name is never searched for a root: vendor/ and ext/ are read by their own
// checks and ESLint skips them, a dot entry is not shipped code.
func skipped(name string) bool {
	return name == "vendor" || name == "ext" || strings.HasPrefix(name, ".")
}

// licenceRoots are the directories below rc that hold a regular licence file, in walk order; the outermost
// wins and is not entered.
func licenceRoots(rc string) (out []string, faults []unread) {
	var walk func(rel string)
	walk = func(rel string) {
		dir := rc
		if rel != "." {
			dir += "/" + rel
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			faults = append(faults, unread{rel, &lint.WalkError{Path: dir, Err: err}})
		}
		for _, e := range entries {
			n := e.Name()
			if !e.IsDir() || skipped(n) {
				continue
			}
			sub := n
			if rel != "." {
				sub = rel + "/" + n
			}
			if strings.ContainsAny(sub, globMeta) {
				continue
			}
			if hasLicence(rc + "/" + sub) {
				out = append(out, sub)
				continue
			}
			walk(sub)
		}
	}
	walk(".")
	return out, faults
}

// hasLicence reports whether directory dir holds a regular licence file of its own.
func hasLicence(dir string) bool {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.Type().IsRegular() && LicenceFile(e.Name()) {
			return true
		}
	}
	return false
}
