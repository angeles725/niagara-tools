package vendored

import (
	"errors"
	"os"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/thirdparty"
)

// A third-party root (package thirdparty: a directory below rc with a licence file, or one that
// rc/vendor/THIRD-PARTY.md declares, issue #1354) is vendored code outside vendor/. Its files are checked like
// those of rc/vendor, against the same ledger, listed by their path below rc/ (app/lib/three/OrbitControls.js)
// where a vendor/ file is listed by its path below rc/vendor/.

// vfile is one vendored file: the name its ledger row carries, the path a finding names, and whether it lies
// under a third-party root.
type vfile struct {
	row, path string
	inRoot    bool
}

// vendoredFiles lists the vendored code of the rc dir: the files of rc/vendor that are no note, then those of
// each third-party root.
func vendoredFiles(rc string) ([]vfile, error) {
	var out []vfile
	dir := rc + "/vendor"
	st, err := os.Stat(dir)
	if err != nil && !os.IsNotExist(err) {
		return nil, errors.New("cannot read " + dir + ": " + err.Error())
	}
	for tree := range thirdparty.Files(rc).Walk(err == nil && st.IsDir(), listVisible) {
		if len(tree.Errors) > 0 {
			return nil, errors.New("cannot list every file under " + tree.Dir + ": " + tree.Errors[0].Error())
		}
		base := rc
		if tree.Vendor {
			base = tree.Dir
		}
		for _, f := range tree.Paths {
			if rel := strings.TrimPrefix(f, base+"/"); !isNote(rel) {
				out = append(out, vfile{row: rel, path: f, inRoot: !tree.Vendor})
			}
		}
	}
	return out, nil
}

// listVisible keeps the lint engine's dot and *-worktrees pruning and first-error policy.
func listVisible(dir string) ([]string, []error) {
	files, err := lint.Walk(dir, lint.Selection{Names: []string{"*"}})
	if err != nil {
		return nil, []error{err}
	}
	return files, nil
}

// rootsHint is the sentence a missing-ledger WARN adds when a file lies under a third-party root.
func rootsHint(files []vfile) string {
	for _, f := range files {
		if f.inRoot {
			return "; a file under a third-party root is listed by its path below rc/"
		}
	}
	return ""
}
