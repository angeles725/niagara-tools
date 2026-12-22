package puretest

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

var missingPackage = regexp.MustCompile(`package ([\w.]+) does not exist`)

// runnable are the sources --all compiles, and how many were left out for want of a jar. It prints one SKIP line for each TestNG station test and, when a
// declared jar is not here, for each test that does not compile for want of it.
func (r *run) runnable(t toolset, sourcepath string, sources []string) (kept []string, noJar int) {
	for _, src := range sources {
		rel := strings.TrimPrefix(src, t.rt+"/")
		switch {
		case isStationTest(src):
			r.die(ExitOK, msgSkipStation, rel)
		case len(t.deps.missing) > 0 && r.lacksJar(t, sourcepath, src):
			r.die(ExitOK, msgSkipJar, rel, strings.Join(t.deps.missing, ", "), filepath.Base(t.rt))
			noJar++
		default:
			kept = append(kept, src)
		}
	}
	return kept, noJar
}

// lacksJar compiles one test on its own, quietly, and is true when javac misses a package that neither the JDK,
// Niagara nor any source root holds. Any other failure keeps the test, so the run reports it as an error.
func (r *run) lacksJar(t toolset, sourcepath, src string) bool {
	tmp, err := os.MkdirTemp(r.scratch, tempPattern)
	if err != nil {
		return false
	}
	defer os.RemoveAll(tmp)
	defer removeOnSignal(tmp)()
	var out bytes.Buffer
	quiet := &run{cli.Stdio{Out: &out, Err: &out, Getenv: r.s.Getenv}, r.scratch}
	if quiet.compile(&javacProbe{}, tmp, t.deps.classPath(t.junits[0]), sourcepath, []string{src}) == 0 {
		return false
	}
	for _, m := range missingPackage.FindAllStringSubmatch(out.String(), -1) {
		if !platformPackage(m[1]) && !inSources(sourcepath, m[1]) {
			return true
		}
	}
	return false
}

func platformPackage(name string) bool {
	for _, prefix := range []string{"java.", "javax.", "com.tridium."} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func inSources(sourcepath, name string) bool {
	for _, root := range strings.Split(sourcepath, ":") {
		if found, _ := filepath.Glob(root + "/" + strings.ReplaceAll(name, ".", "/") + "/*.java"); len(found) > 0 {
			return true
		}
	}
	return false
}
