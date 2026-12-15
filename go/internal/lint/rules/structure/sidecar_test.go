package structure

import (
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint"

	"github.com/angeles725/niagara-tools/go/internal/testutil"
)

// #1567 F4: a sidecar (gradle.properties, settings.gradle.kts, build.gradle.kts, BUILD-STATE.md) is read from disk
// once per run, however many of L10-L16 look at it, and the rows are the same as with a read per rule.
func TestSidecarsAreReadOnceAndTheRowsStayTheSame(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTree(t, dir, map[string]string{
		".git/HEAD": "x\n", "A/gradle.properties": "niagara_home=/opt/n4\norg.gradle.java.installations.auto-detect=false\n",
		"A/settings.gradle.kts": "// root\n", "A/build.gradle.kts": `plugins { id("com.tridium.niagara-signing") }` + "\n",
		"A/BUILD-STATE.md": "# state\n", "A/Foo-rt/module-include.xml": "<types/>\n",
		"B/gradle.properties": "niagara_home=/opt/other\n", "B/Foo-rt/module-include.xml": "<types/>\n",
	})
	var mu sync.Mutex
	reads := map[string]int{}
	orig := lint.SidecarOpen
	lint.SidecarOpen = func(p string) ([]byte, error) {
		mu.Lock()
		reads[p]++
		mu.Unlock()
		return os.ReadFile(p)
	}
	t.Cleanup(func() { lint.SidecarOpen = orig })
	code, out, errs := run(dir + "/A")
	if code != 1 || errs != "" || !strings.Contains(out, "L13: divergent niagara_home") || !strings.Contains(out, "L15") {
		t.Fatalf("exit %d stderr %q out\n%s\nwant the L13 and L15 rows", code, errs, out)
	}
	for _, f := range []string{"A/gradle.properties", "A/settings.gradle.kts", "A/build.gradle.kts", "A/BUILD-STATE.md", "B/gradle.properties"} {
		if n := reads[dir+"/"+f]; n != 1 {
			t.Errorf("%s was read %d times from disk, want once", f, n)
		}
	}
	// the cache lives for one run: a second run reads again, and sees an edit.
	testutil.WriteTree(t, dir, map[string]string{"B/gradle.properties": "niagara_home=/opt/n4\n"})
	code, out, _ = run(dir + "/A")
	if strings.Contains(out, "L13") || reads[dir+"/B/gradle.properties"] != 2 {
		t.Errorf("second run: exit %d, B read %d times, out\n%s\nwant a fresh read and no L13 row", code, reads[dir+"/B/gradle.properties"], out)
	}
}
