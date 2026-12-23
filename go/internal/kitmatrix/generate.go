package kitmatrix

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/gen"
	"github.com/angeles725/niagara-tools/go/internal/lintindex"
)

func readData(root, stem string, v any, s cli.Stdio) int {
	missing, err := load(root, stem, v)
	switch {
	case missing:
		fmt.Fprintf(s.Err, "%s: %v\n", tool, err)
		return gen.ExitEnv
	case err != nil:
		fmt.Fprintf(s.Err, "%s: %s.json: %v\n", tool, stem, err)
		return gen.ExitStale
	}
	return gen.ExitOK
}

func report(p problems, s cli.Stdio) int {
	for _, line := range p {
		fmt.Fprintf(s.Err, "%s: %s\n", tool, line)
	}
	if len(p) > 0 {
		return gen.ExitStale
	}
	return gen.ExitOK
}

func templateDirs(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, "templates"))
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	return dirs, err
}

// render reads both data files, checks them against the tree and returns the two tables.
func render(root string, types []string, s cli.Stdio) (map[string]string, int) {
	var modules moduleData
	var versions versionData
	if code := readData(root, modulesStem, &modules, s); code != gen.ExitOK {
		return nil, code
	}
	if code := readData(root, versionsStem, &versions, s); code != gen.ExitOK {
		return nil, code
	}
	dirs, err := templateDirs(root)
	if err != nil {
		fmt.Fprintf(s.Err, "%s: %v\n", tool, err)
		return nil, gen.ExitEnv
	}
	lints, lintProblems, _, err := lintindex.Scan(filepath.Join(root, "toolbelt"))
	if err != nil {
		fmt.Fprintf(s.Err, "%s: %v\n", tool, err)
		return nil, gen.ExitEnv
	}
	p := append(checkModules(modules, root, types, dirs), checkVersions(versions, root)...)
	for _, l := range lintProblems {
		p.add("toolbelt/%s: %s", l.Name, l.Reason)
	}
	if code := report(p, s); code != gen.ExitOK {
		return nil, code
	}
	return map[string]string{modulesStem: renderModules(modules, lints), versionsStem: renderVersions(versions)}, gen.ExitOK
}

func generate(root string, check bool, types []string, s cli.Stdio) int {
	tables, code := render(root, types, s)
	if code != gen.ExitOK {
		return code
	}
	for _, stem := range []string{modulesStem, versionsStem} {
		path := filepath.Join(root, stem+".md")
		if !check {
			if c := (gen.File{Tool: tool, Path: path, Content: tables[stem]}).Write(s); c != gen.ExitOK {
				return c
			}
			continue
		}
		if have, err := os.ReadFile(path); err != nil || string(have) != tables[stem] {
			fmt.Fprintf(s.Err, "%s: %s.md is stale: run %s without --check\n", tool, stem, tool)
			code = gen.ExitStale
		}
	}
	return code
}
