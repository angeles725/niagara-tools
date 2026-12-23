package mirrorhome

import (
	"os"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/reportmodule"
)

// B8: a rerun on a mirror keeps what build.sh put in .mirror-replaced/: the only copies of the jars it replaced.
func TestARerunKeepsTheReplacedJars(t *testing.T) {
	for _, slash := range []string{"", "/"} {
		f := newFixture(t)
		mir := f.path("mir") + slash
		f.wants("first", f.mirror(f.path("nh"), mir), ExitOK, "mirror ready: "+mir+"  (3 jars linked, modules/ writable, excluded: none)\n", "")
		kept := f.path("mir/" + reportmodule.ReplacedDir)
		f.mkdir("mir/" + reportmodule.ReplacedDir)
		for name, content := range map[string]string{"Demo-rt.jar.0123456789ab": "the jar the station runs", "Demo-rt.jar.first": "0123456789ab\n"} {
			if err := os.WriteFile(kept+"/"+name, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		f.touch("mir/modules/built.jar")
		before := f.tree("mir/" + reportmodule.ReplacedDir)
		f.wants("rerun"+slash, f.mirror(f.path("nh"), mir), ExitOK, "mirror ready: "+mir+"  (3 jars linked, modules/ writable, excluded: none)\n", "")
		f.unchanged("rerun"+slash, "mir/"+reportmodule.ReplacedDir, before)
		if b, _ := os.ReadFile(kept + "/Demo-rt.jar.0123456789ab"); string(b) != "the jar the station runs" {
			t.Errorf("rerun%s: the kept jar holds %q", slash, b)
		}
		if _, err := os.Lstat(f.path("mir/modules/built.jar")); err == nil {
			t.Errorf("rerun%s: a build leftover survived", slash)
		}
	}
}
