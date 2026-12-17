package lint

import "github.com/angeles725/niagara-tools/go/internal/javasrc"

// JoinedScan accumulates files in walk order. A joined scan finishes after all
// roots; a root scan finishes before the next root. Neither reports after a stopping error.
type JoinedScan interface {
	Add(*javasrc.File)
	Finish() ([]Finding, error)
}

// Joined tree rules that only aggregate per-file results can avoid holding the
// sources. Other joined rules still need all files together for CheckTree.
type incrementalTree interface {
	NewJoinedScan() JoinedScan
}

func joinedScans(specs []Spec) []JoinedScan {
	scans := make([]JoinedScan, len(specs))
	for i, sp := range specs {
		if !sp.Joined {
			continue
		}
		if rule, ok := sp.Tree.(incrementalTree); ok {
			scans[i] = rule.NewJoinedScan()
		} else {
			scans[i] = &joinedFiles{rule: sp.Tree}
		}
	}
	return scans
}

type joinedFiles struct {
	rule  TreeRule
	files []*javasrc.File
}

func (j *joinedFiles) Add(f *javasrc.File)        { j.files = append(j.files, f) }
func (j *joinedFiles) Finish() ([]Finding, error) { return j.rule.CheckTree(j.files) }

// rootScans preserves CheckTree's per-root scope and reporting order. Unlike
// joinedScans it never carries state from one source directory to the next.
func rootScans(specs []Spec, stopped []bool) []JoinedScan {
	scans := make([]JoinedScan, len(specs))
	for i, sp := range specs {
		if stopped[i] || sp.Joined || sp.Tree == nil {
			continue
		}
		if r, ok := sp.Tree.(interface{ NewRootScan() JoinedScan }); ok {
			scans[i] = r.NewRootScan()
		} else {
			scans[i] = &joinedFiles{rule: sp.Tree}
		}
	}
	return scans
}
