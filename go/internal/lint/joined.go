package lint

import "github.com/angeles725/niagara-tools/go/internal/javasrc"

// JoinedScan is a fresh accumulator for one rule in one Run. Add sees files in
// walk order. Finish reports after all roots, never after a stopping error.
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
