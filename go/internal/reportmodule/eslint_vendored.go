package reportmodule

import "github.com/angeles725/niagara-tools/go/internal/thirdparty"

// A third-party library kept under another directory than src/rc/vendor (a 3D app's lib/three/ holding its
// addons and their LICENSE) is not the module's own code, and ESLint's style rules (no-console, eqeqeq) then
// FAIL once per upstream line (issue #1354). A third-party root (package thirdparty: a directory below src/rc
// with a licence file, or one rc/vendor/THIRD-PARTY.md declares) is told to ESLint as an ignore pattern and one
// WARN row names it; lint-vendor-floor and lint-vendored read it where it is. Not read: a BUILD-STATE
// `vendored_roots:` list.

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
			" (third-party code: ESLint skips it; the ES floor and known-defects checks read it where it is)")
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

// judgeRc reports whether lint-vendor-floor and lint-vendored have something to read under rc: a vendor/ to
// judge (toJudge) or a third-party root (thirdparty.Roots).
func judgeRc(rc string) bool { return toJudge(rc+"/vendor") || len(thirdparty.Roots(rc)) > 0 }
