package verifymodule

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/modulemap"
)

// emptyDecls is the empty-part declarations of the --src module's MODULE-MAP.md (#1744); none without --src or a map.
func (r *run) emptyDecls() []modulemap.EmptyPart {
	p := r.src + "/" + lint.MapFile
	if r.src == "" || !lint.IsFile(p) {
		return nil
	}
	data, ok := r.readFile(p)
	if !ok {
		return nil
	}
	return modulemap.EmptyParts(strings.Split(string(data), "\n"))
}

// emptyDecl is the declaration that holds for the current jar's part, and what the jar, or the part's
// src/, holds against it ("" for a part that is empty).
func (r *run) emptyDecl() (d modulemap.EmptyPart, stale string, ok bool) {
	name := basename(r.jar.path, ".jar")
	for _, d := range r.emptyDecls() {
		if d.Problem != "" || !strings.HasSuffix(name, "-"+d.Profile) {
			continue
		}
		rc := 0
		for _, n := range r.jar.names {
			if strings.HasPrefix(n, "rc/") && !strings.HasSuffix(n, "/") {
				rc++
			}
		}
		classes := len(r.jar.classes())
		if src := r.src + "/" + name + "/src"; classes == 0 && lint.IsDir(src) {
			classes = len(r.javaFiles(src)) // source the jar should hold
		}
		return d, modulemap.EmptyPartContent(classes, rc, len(r.jar.types)), true
	}
	return d, "", false
}

// refused words the declarations a class-less jar's FAIL row could not use: its own part's and an unknown profile's.
func (r *run) refused() string {
	name, out := basename(r.jar.path, ".jar"), ""
	for _, d := range r.emptyDecls() {
		if d.Problem != "" && (strings.HasSuffix(name, "-"+d.Profile) || strings.HasPrefix(d.Problem, "unknown profile")) {
			out += fmt.Sprintf("; %s:%d: empty-part refused: %s", lint.MapFile, d.Line, d.Problem)
		}
	}
	return out
}
