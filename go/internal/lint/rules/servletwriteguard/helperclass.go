package servletwriteguard

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// A helper class that names no servlet type (UserRights.mayWrite(name), handed a user name by a servlet) is
// outside the web scope, yet u.getPermissions((Context) u) there is the same self-permission (issue #1256).
// Such a file is read, for that row only, when a web file of its own directory names its type in code: the
// lint reads no import and no type resolution, so a helper in another directory is not seen.

// calledHelpers is the set of paths of the non-web files that a web file of the same directory names by type.
func calledHelpers(files []*javasrc.File) map[string]bool {
	type src struct {
		path  string
		lines []string
		web   bool
	}
	byDir := map[string][]src{}
	for _, f := range files {
		lines, _ := javasrc.BlankLiterals(f.Stripped(), nil)
		dir := filepath.Dir(f.Path)
		byDir[dir] = append(byDir[dir], src{f.Path, lines, anyLine(lines, web.MatchString)})
	}
	out := map[string]bool{}
	for _, group := range byDir {
		for _, h := range group {
			if h.web {
				continue
			}
			re := regexp.MustCompile(notQual + regexp.QuoteMeta(strings.TrimSuffix(filepath.Base(h.path), ".java")) +
				`([^A-Za-z0-9_$]|$)`)
			for _, w := range group {
				if w.web && anyLine(w.lines, re.MatchString) {
					out[h.path] = true
					break
				}
			}
		}
	}
	return out
}

// selfRows is one self-permission row per line that reads a permission off the servlet or the user itself.
func selfRows(lines []string, al map[int]aliases) []lint.Finding {
	var out []lint.Finding
	for i, ln := range lines {
		if isSelf(ln, al[i+1]) {
			out = append(out, lint.Finding{Check: "self-permission", Severity: lint.Fail, Line: i + 1, Msg: msgSelf})
		}
	}
	return out
}
