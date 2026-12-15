package lint

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// DeclaresPersistence reports a non-empty "persistence:" line outside ``` fences in the module root's
// MODULE-MAP.md, the declaration of a module that saves or keeps its files on purpose elsewhere (types/structure.md
// § Module map). No map declares nothing; a map that exists but cannot be read fails the scan closed. The map is
// read through ReadSidecar: once per Run.
func DeclaresPersistence(root string) (bool, error) {
	p := strings.TrimSuffix(root, "/") + "/" + MapFile
	if !IsFile(p) {
		return false, nil
	}
	b, err := ReadSidecar(p)
	if err != nil {
		return false, errors.New("cannot read " + p + ": " + err.Error())
	}
	fenced := false
	for _, raw := range strings.Split(string(b), "\n") {
		l := strings.TrimSpace(raw)
		if strings.HasPrefix(l, "```") {
			fenced = !fenced
			continue
		}
		if v, ok := strings.CutPrefix(l, "persistence:"); ok && !fenced && strings.TrimSpace(v) != "" {
			return true, nil
		}
	}
	return false, nil
}

// PersistenceAbove is DeclaresPersistence for the nearest MODULE-MAP.md above path (a file or a directory), for a
// per-file lint: it walks up from path (made absolute) to the first directory holding a MODULE-MAP.md regular file and
// reads that map; the walk stops after a directory that holds .git, so a map outside the repository is never read, and at
// the filesystem root. No map declares nothing.
func PersistenceAbove(path string) (bool, error) {
	dir, err := filepath.Abs(path)
	if err != nil {
		return false, nil
	}
	if !IsDir(dir) {
		dir = Dirname(dir)
	}
	for {
		if IsFile(dir + "/" + MapFile) {
			return DeclaresPersistence(dir)
		}
		if _, err := os.Stat(dir + "/.git"); err == nil || dir == "/" {
			return false, nil
		}
		dir = Dirname(dir)
	}
}
