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
func parts(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		for _, suffix := range partSuffixes {
			if strings.HasSuffix(e.Name(), suffix) && isDir(filepath.Join(dir, e.Name(), "src")) {
				out = append(out, filepath.Join(dir, e.Name()))
				break
			}
		}
	}
	return out
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

// findRoots lists the module roots at or below path: the directories that hold a part (parts). A root's own
// subdirectories are not searched, so a module's parts are never taken for roots. The list is sorted.
func findRoots(path string) []string {
	var roots []string
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		if len(parts(dir)) > 0 {
			roots = append(roots, dir)
			return
		}
		if depth >= maxDepth {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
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
func javaFiles(root string) []string {
	var files []string
	for _, part := range parts(root) {
		_ = filepath.WalkDir(filepath.Join(part, "src"), func(path string, d os.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() && strings.HasSuffix(path, ".java") {
				files = append(files, path)
			}
			return nil
		})
	}
	sort.Strings(files)
	return files
}
