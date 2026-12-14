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
	if st, err := os.Stat(dir); err != nil && !os.IsNotExist(err) {
		return nil, errors.New("cannot read " + dir + ": " + err.Error())
	} else if err == nil && st.IsDir() {
		files, err := lint.Walk(dir, lint.Selection{Names: []string{"*"}})
		if err != nil {
			return nil, errors.New("cannot list every file under " + dir + ": " + err.Error())
		}
		for _, f := range files {
			if rel := strings.TrimPrefix(f, dir+"/"); !isNote(rel) {
				out = append(out, vfile{row: rel, path: f})
			}
		}
	}
	for _, root := range thirdparty.Roots(rc) {
		files, err := lint.Walk(rc+"/"+root, lint.Selection{Names: []string{"*"}})
		if err != nil {
			return nil, errors.New("cannot list every file under " + rc + "/" + root + ": " + err.Error())
		}
		for _, f := range files {
			if rel := strings.TrimPrefix(f, rc+"/"); !isNote(rel) {
				out = append(out, vfile{row: rel, path: f, inRoot: true})
			}
		}
	}
	return out, nil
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
