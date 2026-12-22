package templatedrift

import (
	"os"
	"path/filepath"
)

// maxFile is the largest source file read: a generated or vendored giant is skipped, not tokenized.
const maxFile = 2 << 20

// finding is one fix located in one file of a module root, with the shape its code has.
type finding struct {
	fix   fix
	file  string // base name, for the report
	shape shape
}

// templateState is what a root holds of one template: every finding, whether it is behind, and whether it already
// calls the shared cores.
type templateState struct {
	name     string
	findings []finding
}

func (s templateState) old() bool {
	for _, f := range s.findings {
		if f.shape == shapeOld {
			return true
		}
	}
	return false
}

// kitCommon is true when every fix of the template that has a shared shape is in it (and at least one is).
func (s templateState) kitCommon() bool {
	seen := false
	for _, f := range s.findings {
		if len(f.fix.shared) == 0 {
			continue
		}
		if f.shape != shapeShared {
			return false
		}
		seen = true
	}
	return seen
}

// check reads the sources of a root and returns, per template found, its state; a template with no located class
// is absent. Templates come in the order of the fix table.
func check(root string, u *unread) []templateState {
	byName := map[string]*templateState{}
	var order []string
	for _, path := range javaFiles(root, u) {
		data, err := os.ReadFile(path)
		u.add(path, err)
		if err != nil || len(data) > maxFile {
			continue
		}
		tokens := tokenize(string(data))
		for _, f := range fixes() {
			if !f.locate.in(tokens) {
				continue
			}
			st := byName[f.template]
			if st == nil {
				st = &templateState{name: f.template}
				byName[f.template] = st
				order = append(order, f.template)
			}
			st.findings = append(st.findings, finding{f, filepath.Base(path), f.judge(tokens)})
		}
	}
	var out []templateState
	for _, name := range []string{templateLogin, templateExport} {
		if st := byName[name]; st != nil {
			out = append(out, *st)
		}
	}
	return out
}
