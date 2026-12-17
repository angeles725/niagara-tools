package stubcompile

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// stage writes the sources javac is to read into a scratch directory under r.Work, each with the slotomatic members
// Emulate adds, and returns their paths with the map from a staged path back to the kit file it came from. The extra
// source directories (a shared module on the source path) are staged the same way. Nothing is written beside the
// originals: a kit file is only ever read.
func (r *Runner) stage(files, extra []string) (staged []string, back map[string]string, dirs []string, err error) {
	dir, err := os.MkdirTemp(r.Work, "slotomatic")
	if err != nil {
		return nil, nil, nil, err
	}
	back = map[string]string{}
	for i, f := range files {
		p := filepath.Join(dir, fmt.Sprintf("f%d", i), filepath.Base(f))
		if err := emulateFile(f, p); err != nil {
			return nil, nil, nil, err
		}
		staged, back[p] = append(staged, p), f
	}
	for k, d := range extra {
		to := filepath.Join(dir, fmt.Sprintf("x%d", k))
		err := filepath.WalkDir(d, func(p string, e fs.DirEntry, werr error) error {
			if werr != nil || e.IsDir() || !strings.HasSuffix(p, ".java") {
				return werr
			}
			rel, _ := filepath.Rel(d, p)
			return emulateFile(p, filepath.Join(to, rel))
		})
		if err != nil {
			return nil, nil, nil, err
		}
		dirs = append(dirs, to)
	}
	return staged, back, dirs, nil
}

// The station-test template holds scaffold-module's link-in placeholder where Java wants a string list
// (scaffoldmodule templateTextRules); the staged copy gets the logic type's slots, as a scaffold would write them,
// so javac checks the template's API instead of stopping at the token. Only that template is filled.
const (
	stationTestTemplate = "/" + kitDir + "/templates/station-test/"
	linkInSlotsToken    = "@LINK_IN_SLOTS@"
	linkInSlotsLogic    = `"setpoint", "interval"`
)

// emulateFile writes the emulated copy of the Java file from to the path to.
func emulateFile(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	src := string(b)
	if strings.Contains(filepath.ToSlash(from), stationTestTemplate) {
		src = strings.ReplaceAll(src, linkInSlotsToken, linkInSlotsLogic)
	}
	return os.WriteFile(to, []byte(Emulate(src)), 0o644)
}
