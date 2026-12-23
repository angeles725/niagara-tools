package lint

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// load reads p as the File every rule gets. ok is false, and the reason reported, for a file that cannot be
// read and for a damaged .java (javasrc.File.Damage), which no rule gets.
func (r *report) load(specs []Spec, root, p string) (f *javasrc.File, ok bool) {
	data, err := os.ReadFile(p)
	if err != nil {
		if shortScanError(specs, root, p) { // awk_lint_each printed the shell's reason only
			r.envError(0, fmt.Sprintf("cannot scan %s: %s", p, strerror.Text(err)))
		} else { // awk_lint_run printed the first line of awk's own error
			r.envError(0, fmt.Sprintf("cannot scan %s: awk: fatal: cannot open file `%s' for reading: %s", p, p, strerror.Text(err)))
		}
		return nil, false
	}
	lines, _ := javasrc.Lines(bytes.NewReader(data)) // a bytes.Reader never fails
	f = javasrc.NewFile(p, lines)
	if strings.HasSuffix(p, ".java") {
		if why := f.Damage(); why != "" {
			r.envError(0, fmt.Sprintf("cannot scan %s: %s", p, why))
			return nil, false
		}
	}
	return f, true
}
