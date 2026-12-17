package runtimelab

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/fsutil"
	"github.com/angeles725/niagara-tools/go/internal/stubcompile"
)

// labModule is the rt part of the lab module, found from this file (internal/runtimelab/ is two levels under go/).
var labModule = func() string {
	_, file, _, _ := runtime.Caller(0)
	repo := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(file))))
	return filepath.Join(repo, "build-n4-module-kit", "labs", "RuntimeLab", "RuntimeLab", "RuntimeLab-rt")
}()

// slotomaticMain runs Slot-o-Matic on the source tree given as the first argument, as gradle's :slotomatic does.
const slotomaticMain = `import com.tridium.slottool.Slotomatic;
import java.nio.file.*;
public class Run { public static void main(String[] a) throws Exception {
  Slotomatic.builder().withModulePath(Paths.get(a[0])).withPaths(java.util.Collections.singletonList(Paths.get(a[0])))
    .compile().failOnInvalidFile().runSlotomatic(); } }
`

// niagaraJars finds the pieces of a Niagara install the compile needs; ok is false (the test skips) without them.
func niagaraJars(t *testing.T) (cp string) {
	t.Helper()
	homes := []string{os.Getenv("NIAGARA_HOME")}
	more, _ := filepath.Glob("/mnt/c/Niagara/*")
	homes = append(homes, more...)
	for _, h := range homes {
		slot, _ := filepath.Glob(filepath.Join(h, "etc/m2/repository/com/tridium/tools/niagara-slotomatic-library/*/*.jar"))
		home, _ := os.UserHomeDir()
		parser, _ := filepath.Glob(filepath.Join(home,
			".gradle/caches/modules-2/files-2.1/com.github.javaparser/javaparser-core/3.25.5/*/javaparser-core-3.25.5.jar"))
		baja, nre := filepath.Join(h, "modules/baja.jar"), filepath.Join(h, "bin/ext/nre.jar")
		if len(slot) == 0 || len(parser) == 0 || !fsutil.Exists(baja) || !fsutil.Exists(nre) {
			continue
		}
		return strings.Join([]string{slot[0], parser[0], baja, nre}, ":")
	}
	t.Skip("no Niagara install with Slot-o-Matic, baja.jar and nre.jar, or no javaparser 3.25.5 in the gradle cache " +
		"(local-only: the jars are not on a runner)")
	return ""
}

// Rule: the Baja adapters of the lab module compile against the Niagara install once Slot-o-Matic has written their
// generated region, as the build does (-proc:none, Java 8), and each of the four types gets its class.
func TestTheLabModuleCompilesAgainstTheInstall(t *testing.T) {
	cp := niagaraJars(t)
	for _, tool := range []string{"java", "javac"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not on PATH")
		}
	}
	work := t.TempDir()
	src := filepath.Join(work, "rt")
	if out, err := exec.Command("cp", "-r", labModule, src).CombinedOutput(); err != nil {
		t.Fatalf("copy: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(work, "Run.java"), []byte(slotomaticMain), 0o644); err != nil {
		t.Fatal(err)
	}
	release, err := stubcompile.ReleaseFlags("javac") // JDK 8's javac has no --release
	if err != nil {
		t.Fatal(err)
	}
	// Run.java is compiled, then its class launched: Java 8 has no source-file mode
	runArgs := append(append([]string{}, release...), "-nowarn", "-d", work, "-cp", cp, filepath.Join(work, "Run.java"))
	if out, err := exec.Command("javac", runArgs...).CombinedOutput(); err != nil {
		t.Fatalf("javac Run.java: %v\n%s", err, out)
	}
	if out, err := exec.Command("java", "-cp", work+string(os.PathListSeparator)+cp, "Run", src).CombinedOutput(); err != nil {
		t.Fatalf("slotomatic: %v\n%s", err, out)
	}
	var files []string
	filepath.Walk(filepath.Join(src, "src"), func(p string, fi os.FileInfo, _ error) error {
		if strings.HasSuffix(p, ".java") {
			files = append(files, p)
		}
		return nil
	})
	classes := filepath.Join(work, "classes")
	if err := os.Mkdir(classes, 0o755); err != nil { // JDK 8's javac does not create the -d directory
		t.Fatal(err)
	}
	args := append(append(release, "-nowarn", "-proc:none", "-d", classes, "-cp", cp), files...)
	if out, err := exec.Command("javac", args...).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	for _, c := range []string{"BLabThreadProbe", "BLabSlowChanged", "BLabCoalesce", "BLabMonitorHold"} {
		if !fsutil.Exists(filepath.Join(classes, "com/angeles/RuntimeLab", c+".class")) {
			t.Errorf("no class for %s", c)
		}
	}
}

// Rule: the committed sources are the pre-slotomatic scaffold (no generated region), a type per source, and an idle
// component never blocks: the delay and hold slots default to 0.
func TestTheLabSourcesAreScaffoldedAndSafeWhenIdle(t *testing.T) {
	for _, c := range []struct{ file, want string }{
		{"BLabSlowChanged", `name = "sleepMs", type = "int", defaultValue = "0"`},
		{"BLabMonitorHold", `name = "holdMs", type = "int", defaultValue = "0"`},
	} {
		data, err := os.ReadFile(filepath.Join(labModule, "src/com/angeles/RuntimeLab", c.file+".java"))
		if err != nil || !strings.Contains(string(data), c.want) {
			t.Errorf("%s: %v (want %q)", c.file, err, c.want)
		}
		if strings.Contains(string(data), "BEGIN BAJA AUTO GENERATED CODE") {
			t.Errorf("%s carries a generated region; the scaffold is pre-slotomatic", c.file)
		}
	}
	inc, _ := os.ReadFile(filepath.Join(labModule, "module-include.xml"))
	for _, n := range labNames {
		if !strings.Contains(string(inc), `name="`+n+`"`) {
			t.Errorf("module-include.xml has no type %s", n)
		}
	}
}
