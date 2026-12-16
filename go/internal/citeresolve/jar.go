package citeresolve

import (
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/citeparse"
)

type jarResolver struct{ e *Engine }

// Resolve finds the jar of a javap or jar-entry pointer in organized/, else in the Gradle cache; what javap
// printed, and the entry inside the jar, are not checked.
func (r jarResolver) Resolve(p citeparse.Pointer, _ *Card) Result {
	jar := filepath.Base(p.Target)
	f, err := first(jar, r.e.organizedDirs(strings.TrimSuffix(jar, ".jar"))...)
	if err == nil && f == "" {
		f, err = r.e.gradleJar(jar)
	}
	switch {
	case err != nil:
		return toolError(err)
	case f == "":
		return Result{Status: MissingFile, Detail: "no " + jar + " under organized/ or the Gradle cache"}
	}
	unchecked := "javap output"
	if p.Kind == citeparse.Jar {
		unchecked = "entry " + p.File
	}
	return Result{Status: Resolved, File: f, Detail: "jar " + f + " [" + unchecked + " not checked]"}
}

// gradleCacheJars are the Gradle cache layouts that hold a jar by its file name, relative to the Gradle
// user home: the plugin jars cache and the dependency cache. Fixed depths, so a lookup never walks the cache.
var gradleCacheJars = [][]string{
	{"caches", "jars-*", "*"},
	{"caches", "modules-2", "files-2.1", "*", "*", "*", "*"},
}

// gradleJar is the first copy of jar in the Gradle cache ("" when none, or no Gradle home is known).
func (e *Engine) gradleJar(jar string) (string, error) {
	if e.roots.Gradle == "" {
		return "", nil
	}
	for _, layout := range gradleCacheJars {
		hits, err := filepath.Glob(filepath.Join(append(append([]string{e.roots.Gradle}, layout...), globEscape.Replace(jar))...))
		if err != nil {
			return "", err
		}
		if len(hits) > 0 {
			return hits[0], nil
		}
	}
	return "", nil
}

// globEscape quotes the glob metacharacters of a file name.
var globEscape = strings.NewReplacer(`\`, `\\`, "*", `\*`, "?", `\?`, "[", `\[`)
