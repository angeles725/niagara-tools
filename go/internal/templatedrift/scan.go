package templatedrift

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// maxDepth bounds the walk below a given path: a group of module roots, one level more for a client folder.
const maxDepth = 8

// skipDir are directories no module root is looked for in: build output, caches, dependencies and snapshots.
var skipDir = map[string]bool{".git": true, ".gradle": true, "build": true, "node_modules": true,
	".deploy-baseline": true, "_backups": true, ".build": true}

// partSuffixes are the runtime profiles a part directory is named for (<Module>-rt, -ux, -wb, -se).
var partSuffixes = []string{"-rt", "-ux", "-wb", "-se"}

// parts are the part directories of dir that hold a src/ directory.
func parts(dir string, u *unread) []string {
	entries, err := os.ReadDir(dir)
	u.add(dir, err)
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		for _, suffix := range partSuffixes {
			if !strings.HasSuffix(e.Name(), suffix) {
				continue
			}
			st, err := os.Stat(filepath.Join(dir, e.Name(), "src"))
			if err != nil {
				u.add(filepath.Join(dir, e.Name()), err)
			}
			if err == nil && st.IsDir() {
				out = append(out, filepath.Join(dir, e.Name()))
				break
			}
		}
	}
	return out
}

// findRoots lists the module roots at or below path: the directories that hold a part (parts). A root's own
// subdirectories are not searched, so a module's parts are never taken for roots. The list is sorted.
func findRoots(path string, u *unread) []string {
	var roots []string
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		if len(parts(dir, u)) > 0 {
			roots = append(roots, dir)
			return
		}
		if depth >= maxDepth {
			return
		}
		entries, err := os.ReadDir(dir)
		u.add(dir, err)
		for _, e := range entries {
			if e.IsDir() && !skipDir[e.Name()] && !strings.HasPrefix(e.Name(), ".") {
				walk(filepath.Join(dir, e.Name()), depth+1)
			}
		}
	}
	walk(path, 0)
	sort.Strings(roots)
	return roots
}

// javaFiles lists the .java files below the src/ of every part of the root, sorted.
func javaFiles(root string, u *unread) []string {
	var files []string
	for _, part := range parts(root, u) {
		_ = filepath.WalkDir(filepath.Join(part, "src"), func(path string, d os.DirEntry, err error) error {
			u.add(path, err)
			if err == nil && d.Type().IsRegular() && strings.HasSuffix(path, ".java") {
				files = append(files, path)
			}
			return nil
		})
	}
	sort.Strings(files)
	return files
}
