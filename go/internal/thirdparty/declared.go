package thirdparty

import (
	"os"
	"path"
	"regexp"
	"strings"
)

// LedgerFile is the note a module keeps beside its vendored libraries (types/frontend-standard.md, Vendored
// libraries); a line of it that reads `vendored-root: <path below rc>` declares a third-party root with no
// licence file of its own. A list-item marker and a code span around the path are allowed.
const LedgerFile = "vendor/THIRD-PARTY.md"

var declaredLine = regexp.MustCompile("^\\s*(?:[-*+]\\s+)?vendored-root:\\s*`?([^`\\s]+)`?\\s*$")

// declaredRoots are the directories rc/vendor/THIRD-PARTY.md names that exist below rc and are fit to be roots.
func declaredRoots(rc string) []string {
	text, err := os.ReadFile(rc + "/" + LedgerFile)
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(text), "\n") {
		m := declaredLine.FindStringSubmatch(strings.TrimRight(line, "\r"))
		if m == nil {
			continue
		}
		if rel, ok := cleanRoot(m[1]); ok && isDir(rc+"/"+rel) {
			out = append(out, rel)
		}
	}
	return out
}

// cleanRoot is p as a slash path below rc, or false when p leaves rc, is rc itself, is absolute, holds a glob
// character or runs through vendor/, ext/ or a dot entry.
func cleanRoot(p string) (string, bool) {
	rel := path.Clean(p)
	if rel == "." || path.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, "../") || strings.ContainsAny(rel, globMeta) {
		return "", false
	}
	for _, seg := range strings.Split(rel, "/") {
		if skipped(seg) {
			return "", false
		}
	}
	return rel, true
}

// isDir reports whether p is a directory itself, not a link to one.
func isDir(p string) bool {
	st, err := os.Lstat(p)
	return err == nil && st.IsDir()
}
