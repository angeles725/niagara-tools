package structure

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/props"
)

// a java.util.Properties line: indent, key, "=" or ":" or blanks; then a drive path ("C\:" escaped
// too), a POSIX path or a UNC share (truth audit 2026-10-22 T7: the bash regex took only key=X:\). The
// keys are the shared host build-location keys (props.BuildLocationKeys, R10-D8) plus user_home.
var hostPath = regexp.MustCompile(`^[ \t\f]*(` + hostKeys() + `)([ \t\f]*[=:][ \t\f]*|[ \t\f]+)([A-Za-z]\\?:[\\/]|/|\\\\)`)

// hostPaths is L10: every gradle.properties under the root (dot directories pruned), then the one in
// each parent directory up to the first holding a .git directory, may not pin an absolute host path.
func (s *scan) hostPaths() {
	for _, p := range s.files(s.root, true, "gradle.properties") {
		s.hostPath(p)
	}
	for dir := s.root; ; {
		up := lint.Dirname(dir)
		if up == dir {
			break
		}
		dir = up
		s.hostPath(dir + "/gradle.properties")
		if lint.IsDir(dir + "/.git") {
			break
		}
	}
}

// hostPath rows one gradle.properties. A host build-location key outside the kit's fixtures and templates is
// a WARN: it belongs in the user-level gradle.properties, where every machine sets its own (R10-D8;
// BUILD-LOOP.md bring-up step 2). Every other host path, and those keys in a kit fixture or template
// (METHODOLOGY.md K16), is the FAIL.
func (s *scan) hostPath(p string) {
	if !lint.IsFile(p) {
		return
	}
	template := inKitTemplate(p)
	for i, ln := range s.lines(p) {
		m := hostPath.FindStringSubmatch(ln)
		switch {
		case m == nil:
		case props.BuildLocationKey(m[1]) && !template:
			s.out = append(s.out, lint.Finding{Severity: lint.Warn, Path: p, Line: i + 1, Msg: "L10: " + m[1] +
				" is a host build-location key: migrate it to the user-level gradle.properties (BUILD-LOOP.md bring-up step 2)"})
		default:
			s.out = append(s.out, lint.Finding{Path: p, Line: i + 1,
				Msg: "L10: absolute host path in gradle.properties (tracked or not: pass host paths with -P, as build.sh does)"})
		}
	}
}

// hostKeys is the L10 key alternation: the shared build-location keys and user_home, regexp-quoted.
func hostKeys() string {
	keys := append(props.BuildLocationKeys(), "user_home")
	for i, k := range keys {
		keys[i] = regexp.QuoteMeta(k)
	}
	return strings.Join(keys, "|")
}

// kitTemplates are the kit trees K16 keeps dev-machine paths out of, matched on the absolute path.
var kitTemplates = []string{"/build-n4-module-kit/fixtures/", "/build-n4-module-kit/templates/"}

// inKitTemplate: p, made absolute so a relative root resolves too, lies under a kit fixture or template.
func inKitTemplate(p string) bool {
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	p = filepath.ToSlash(p)
	for _, t := range kitTemplates {
		if strings.Contains(p, t) {
			return true
		}
	}
	return false
}
