package verifymodule

import (
	"fmt"
	"os"
	"slices"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// javaFiles is the bash java_files: every *.java under root through the shared walk (dot and *-worktrees
// dirs pruned, D9b). A sub-directory the walk cannot enter is named on stderr once per run and makes the
// verdict INCOMPLETE (exit 3); the files it did list are still checked.
func (r *run) javaFiles(root string) []string { return r.walk(root, "*.java") }

// walk is every regular file named name under root through the shared walk, a walk error handled as
// javaFiles says.
func (r *run) walk(root, name string) []string {
	files, err := lint.Walk(root, lint.Selection{Names: []string{name}})
	if err != nil {
		// One line per unreadable directory, however many walks (src/ and the profile dir) reach it.
		if !slices.Contains(r.walkErrs, err.Error()) {
			r.walkErrs = append(r.walkErrs, err.Error())
			fmt.Fprintln(r.s.Err, "verify-module: cannot list every file under "+root+": "+err.Error())
		}
	}
	return files
}

// text is a source file as grep reads it, read once per run; false (and the run ends, exit 3) when it
// cannot be read. The bash read it with 2>/dev/null, as empty.
func (r *run) text(path string) (grepText, bool) {
	if t, ok := r.texts[path]; ok {
		return t, true
	}
	data, ok := r.readFile(path)
	if !ok {
		return grepText{}, false
	}
	t := newGrepText(string(data))
	r.texts[path] = t
	return t, true
}

// javaView is one .java as the javasrc-based checks read it: raw (as grep reads it), code (javasrc.Strip:
// comments blanked, literal text kept, line numbers kept) and bare (code with literal contents masked, so
// only code is left).
type javaView struct {
	raw        grepText
	code, bare []string
}

// java is the view of path, built once per run; false (and the run ends, exit 3) when it cannot be read.
func (r *run) java(path string) (*javaView, bool) {
	if v, ok := r.views[path]; ok {
		return v, true
	}
	t, ok := r.text(path)
	if !ok {
		return nil, false
	}
	code, _ := javasrc.Strip(t.lines)
	v := &javaView{raw: t, code: code, bare: javasrc.MaskLiterals(code)}
	r.views[path] = v
	return v, true
}

// readFile is path's bytes; false (and the run ends, exit 3) when it cannot be read.
func (r *run) readFile(path string) ([]byte, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		r.cannotRead(path, strerror.Text(err))
		return nil, false
	}
	return data, true
}
