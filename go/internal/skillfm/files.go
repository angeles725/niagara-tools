package skillfm

import (
	"io/fs"
	"path/filepath"
)

// cardNames are the files of a skill/ directory that carry frontmatter the harness reads.
var cardNames = map[string]bool{"SKILL.md": true, "prompt.md": true}

// Files returns the repository-relative skill/SKILL.md and skill/prompt.md paths under root, sorted. .git,
// node_modules, bin and testdata trees are not read.
func Files(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "bin", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		if cardNames[d.Name()] && filepath.Base(filepath.Dir(path)) == "skill" {
			rel, _ := filepath.Rel(root, path)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out, err
}
