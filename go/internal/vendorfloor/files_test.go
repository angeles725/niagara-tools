package vendorfloor

import (
	"bytes"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func TestMainShipsHiddenAndLicenceScripts(t *testing.T) {
	if testing.Short() {
		t.Skip("runs a node stub")
	}
	t.Parallel()
	dir := rc(t, map[string]string{"z.js": "", "style.css": ""})
	write(t, dir, "lib/LICENSE.js", "")
	write(t, dir, "lib/.hidden/a.cjs", "")
	write(t, dir, "lib/app-worktrees/b.mjs", "")
	write(t, dir, "lib/skip.JS", "")
	var out, stderr bytes.Buffer
	vars := stubNode(t)
	code := Main([]string{dir + "/", "--strict"}, cli.Stdio{
		Out: &out, Err: &stderr, Getenv: func(name string) string { return vars[name] },
	})
	var want strings.Builder
	for _, rel := range []string{"lib/.hidden/a.cjs", "lib/LICENSE.js", "lib/app-worktrees/b.mjs", "vendor/z.js"} {
		want.WriteString(saw(dir, rel))
	}
	check(t, "shipped scripts", code, out.String(), stderr.String(), ExitFail, want.String(), "")
}
