package filesize

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The same ratchet for the kit's shell and JavaScript tools (issue #1502): a *.sh or *.js file under
// build-n4-module-kit/toolbelt or scripts over SoftLimit needs a line in script-debt.txt, in the format and with the
// limits of modularity-debt.txt (a count of HardLimit or less is a ceiling, a count over it is exact, nothing new is
// admitted above it). Paths in the list are relative to the repository root. Tests (*.bats) and the two long guides
// have no gate: ReportOnly lists them so the trend is seen.
const (
	// ScriptDebtFileName is the script debt list, kept in this package's directory beside DebtFileName.
	ScriptDebtFileName = "script-debt.txt"
	// ScriptDebtFile is the script list's path from the repository root, as the messages print it.
	ScriptDebtFile = "go/internal/filesize/" + ScriptDebtFileName
)

var (
	scriptScope = scope{ScriptDebtFile, "toolbelt or scripts file (.sh, .js)"}
	// scriptDirs are the directories measured, from the repository root, and scriptExts the files in them.
	scriptDirs = []string{"build-n4-module-kit/toolbelt", "scripts"}
	scriptExts = []string{".sh", ".js"}
	// reportOnly are what ReportOnly measures: every *.bats directly under tests/ and these guides.
	reportOnly = []string{"build-n4-module-kit/BUILD-LOOP.md", "build-n4-module-kit/types/logic-authoring.md"}
)

// Measured is a file and its line count.
type Measured struct {
	Path  string
	Lines int
}

// CheckScripts measures the shell and JavaScript tools under root, the repository root, against the script debt
// list at debtPath. A missing list, an unreadable file or a tree with none of them is an error, never a pass.
func CheckScripts(root, debtPath string) (Result, error) {
	files, err := scanScripts(root)
	if err != nil {
		return Result{}, err
	}
	data, err := os.ReadFile(debtPath)
	if err != nil {
		return Result{}, fmt.Errorf("filesize: cannot read debt file: %w", err)
	}
	return judgeScope(scriptScope, files, 0, data), nil
}

// UpdateScripts is Update for the script list: it only lowers a count or deletes a line, never adds one.
func UpdateScripts(root, debtPath string) (bool, error) {
	files, err := scanScripts(root)
	if err != nil {
		return false, err
	}
	return updateDebt(files, debtPath)
}

// UpdateIfRequestedScripts runs UpdateScripts only when request, the value of UpdateEnv, is exactly "1".
func UpdateIfRequestedScripts(request, root, debtPath string) (bool, error) {
	if request != "1" {
		return false, nil
	}
	return UpdateScripts(root, debtPath)
}

// scanScripts returns root-relative slash path -> line count for every measured script. node_modules, testdata and
// a name starting with "." are not entered.
func scanScripts(root string) (map[string]int, error) {
	files := map[string]int{}
	for _, dir := range scriptDirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) && path == filepath.Join(root, dir) {
					return nil
				}
				return fmt.Errorf("filesize: cannot read %s: %w", path, err)
			}
			if d.IsDir() {
				if n := d.Name(); n == "node_modules" || n == "testdata" || strings.HasPrefix(n, ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !hasExt(d.Name(), scriptExts) {
				return nil
			}
			n, err := lineCount(path)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, path)
			files[filepath.ToSlash(rel)] = n
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	if len(files) == 0 {
		return nil, errors.New("filesize: no shell or JavaScript tool under " + root + " (an empty scan proves nothing)")
	}
	return files, nil
}

func hasExt(name string, exts []string) bool {
	for _, e := range exts {
		if strings.HasSuffix(name, e) {
			return true
		}
	}
	return false
}

func lineCount(path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("filesize: cannot read %s: %w", path, err)
	}
	return countLines(b), nil
}

// ReportOnly lists, longest first, the files that have no gate and are over SoftLimit: the *.bats files directly
// under tests/ and the two long guides. A file that cannot be read is left out: nothing here can fail a build.
func ReportOnly(root string) []Measured {
	paths, _ := filepath.Glob(filepath.Join(root, "tests", "*.bats"))
	for _, g := range reportOnly {
		paths = append(paths, filepath.Join(root, filepath.FromSlash(g)))
	}
	var out []Measured
	for _, p := range paths {
		n, err := lineCount(p)
		rel, rerr := filepath.Rel(root, p)
		if err == nil && rerr == nil && n > SoftLimit {
			out = append(out, Measured{filepath.ToSlash(rel), n})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Lines != out[j].Lines {
			return out[i].Lines > out[j].Lines
		}
		return out[i].Path < out[j].Path
	})
	return out
}
