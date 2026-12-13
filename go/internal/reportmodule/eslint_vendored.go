package reportmodule

import (
	"os"
	"strings"
)

// A third-party library kept under another directory than src/rc/vendor (a 3D app's lib/three/ holding its
// addons and their LICENSE) is not the module's own code, and ESLint's style rules (no-console, eqeqeq) then
// FAIL once per upstream line (issue #1354). A directory below src/rc, outside vendor/ and ext/, that holds a
// licence file is such a root: ESLint is told to ignore it and one WARN row names it, so the module is asked
// to move it under vendor/ (where vendor-floor and lint-vendored judge it). The rc root itself is the
// module's own and never a root. Not read: THIRD-PARTY.md entries and a BUILD-STATE `vendored_roots:` list.

// licenceFile reports whether a file name is a licence file of another project: LICENSE, LICENCE, COPYING or
// NOTICE, with any extension or suffix after it (LICENSE.md, LICENSE-MIT, COPYING.txt), in any letter case.
func licenceFile(name string) bool {
	up := strings.ToUpper(name)
	for _, p := range []string{"LICENSE", "LICENCE", "COPYING", "NOTICE"} {
		if strings.HasPrefix(up, p) && (len(up) == len(p) || strings.ContainsRune(".-_", rune(up[len(p)]))) {
			return true
		}
	}
	return false
}

// globMeta are the bytes of a path that an --ignore-pattern would read as a glob; such a root is not ignored.
const globMeta = `*?[]{}()!\`

// thirdPartyRoots are the directories below rc (slash paths relative to rc, in walk order) that hold a regular
// licence file, outside vendor/, ext/ and dot entries; the outermost root wins and is not entered. A name with a
// glob character is left out: ESLint would take it for a pattern.
func thirdPartyRoots(rc string) []string {
	var out []string
	var walk func(rel string)
	walk = func(rel string) {
		entries, _ := os.ReadDir(rc + "/" + rel)
		for _, e := range entries {
			n := e.Name()
			if !e.IsDir() || n == "vendor" || n == "ext" || strings.HasPrefix(n, ".") {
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
	return out
}

// hasLicence reports whether directory dir holds a regular licence file of its own.
func hasLicence(dir string) bool {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.Type().IsRegular() && licenceFile(e.Name()) {
			return true
		}
	}
	return false
}

// ignoreArgs are the ESLint arguments that skip the roots.
func ignoreArgs(roots []string) []string {
	var out []string
	for _, r := range roots {
		out = append(out, "--ignore-pattern", r+"/**")
	}
	return out
}

// vendoredRows is one WARN row per root, after the ESLint rows of the artifact.
func (r *report) vendoredRows(a artifact, roots []string) {
	for _, root := range roots {
		r.emit(a.name, warn, "eslint", "vendored code outside vendor/: "+root+
			" (holds a third-party LICENSE; ESLint skips it; move it under vendor/ for the ES floor and known-defects checks)")
	}
}

// isRoot reports whether path (below top) is one of the roots, which are relative to top.
func isRoot(top, path string, roots []string) bool {
	for _, r := range roots {
		if path == top+"/"+r {
			return true
		}
	}
	return false
}
