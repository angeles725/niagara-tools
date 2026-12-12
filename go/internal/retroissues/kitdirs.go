package retroissues

import (
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/retrorows"
)

// kitDir is a directory of kit retros, the area a row of it gets when nothing in the row names one, and the name of its
// kit: the prefix that tells two retros of one stem apart ("<kit>/<stem>", see collect).
type kitDir struct{ dir, def, kit string }

// kitRetroDirs are the retro directories of the kit: <kitRoot>/retros (build-n4-module) and the sibling
// <repo>/mcp-n4-kit/retros (mcp-n4). Both keep kit names as stems, so a retro in either needs no alias.
func kitRetroDirs(kitRoot string) []kitDir {
	if kitRoot == "" {
		return nil
	}
	return []kitDir{
		{filepath.Join(kitRoot, "retros"), retrorows.AreaBuild, "build-n4-module-kit"},
		{filepath.Join(kitRoot, "..", "mcp-n4-kit", "retros"), retrorows.AreaMCP, "mcp-n4-kit"},
	}
}

// kitDirOf is the kit retro directory that holds path.
func kitDirOf(kitRoot, path string) (kitDir, bool) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return kitDir{}, false
	}
	for _, d := range kitRetroDirs(kitRoot) {
		if root, err := filepath.Abs(d.dir); err == nil && strings.HasPrefix(abs, root+string(filepath.Separator)) {
			return d, true
		}
	}
	return kitDir{}, false
}

// inKit reports whether path is a retro under <kitRoot>/retros or <repo>/mcp-n4-kit/retros.
func inKit(kitRoot, path string) bool {
	_, ok := kitDirOf(kitRoot, path)
	return ok
}

// kitDefaultArea is the area a row of the retro at path gets when it names none: "" outside the kit.
func kitDefaultArea(kitRoot, path string) string {
	d, _ := kitDirOf(kitRoot, path)
	return d.def
}
