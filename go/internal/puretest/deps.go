package puretest

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/ktssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// dependencyCalls are the Gradle configurations whose jars and sibling parts a pure test may use.
var dependencyCalls = map[string]bool{
	"api": true, "implementation": true, "compileOnly": true, "uberjar": true, "testUberjar": true,
	"testImplementation": true, "moduleTestImplementation": true,
}

// deps is what the part's <part>.gradle.kts, and that of each sibling part it names with project(":x"), adds to a
// run: the sibling sources, the declared jars that are here, and the names of those that are not.
type deps struct {
	sources, jars, missing []string
}

// declaredDeps reads them. Nothing is downloaded: a coordinate "g:a:v" is looked up as a-v.jar in the gradle cache,
// a files("x.jar") under the part. A part without a gradle.kts, or one that does not scan, declares nothing.
func declaredDeps(rt string, caches []string) deps {
	var d deps
	parts := []string{rt}
	seen := map[string]bool{}
	for i := 0; i < len(parts); i++ {
		for _, call := range scriptCalls(parts[i]) {
			switch {
			case call.project:
				sibling := filepath.Join(filepath.Dir(rt), strings.TrimPrefix(call.value, ":"))
				if sibling != rt && !slices.Contains(parts, sibling) && lint.IsDir(sibling) {
					parts = append(parts, sibling)
					if src := filepath.Join(sibling, mainSources); lint.IsDir(src) {
						d.sources = append(d.sources, src)
					}
				}
			case strings.HasSuffix(call.value, ".jar"):
				jar := filepath.Join(parts[i], call.value)
				if _, err := os.Stat(jar); err == nil {
					d.jars = append(d.jars, jar)
				} else {
					d.missing = append(d.missing, call.value)
				}
			default:
				name := jarName(call.value)
				if name == "" || name == junitJar || name == hamcrestJar || seen[name] {
					continue
				}
				seen[name] = true
				if found := findCached(caches, name); len(found) > 0 {
					d.jars = append(d.jars, found[0])
				} else {
					d.missing = append(d.missing, name)
				}
			}
		}
	}
	return d
}

// jarName is a-v.jar for the coordinate "g:a:v", "" for anything else (":baja", a $version template).
func jarName(coordinate string) string {
	p := strings.Split(coordinate, ":")
	if len(p) != 3 || p[0] == "" || p[1] == "" || p[2] == "" || strings.Contains(coordinate, "$") {
		return ""
	}
	return p[1] + "-" + p[2] + ".jar"
}

// scriptCall is the string argument of a dependency call; project says it was wrapped in project(...).
type scriptCall struct {
	value   string
	project bool
}

// scriptCalls are the dependency calls of <part>/<part>.gradle.kts: conf("x"), conf(project(":x")), conf(files("x")).
func scriptCalls(part string) []scriptCall {
	text, err := os.ReadFile(filepath.Join(part, filepath.Base(part)+".gradle.kts"))
	if err != nil {
		return nil
	}
	toks, err := ktssrc.Tokens(string(text))
	if err != nil {
		return nil
	}
	var calls []scriptCall
	for i := 0; i+2 < len(toks); i++ {
		if toks[i].Kind != ktssrc.Ident || !dependencyCalls[toks[i].Text] || toks[i+1].Text != "(" {
			continue
		}
		at, project := i+2, false
		if at+2 < len(toks) && toks[at+1].Text == "(" && (toks[at].Text == "project" || toks[at].Text == "files") {
			project = toks[at].Text == "project"
			at += 2
		}
		if toks[at].Kind == ktssrc.String {
			calls = append(calls, scriptCall{toks[at].Value, project})
		}
	}
	return calls
}

// classPath is first followed by the declared jars.
func (d deps) classPath(first ...string) string {
	return strings.Join(append(first, d.jars...), ":")
}

// sourcePath adds the sibling parts' sources that path does not hold yet.
func (d deps) sourcePath(path string) string {
	for _, src := range d.sources {
		if !slices.Contains(strings.Split(path, ":"), src) {
			path += ":" + src
		}
	}
	return path
}

// stationImport marks a TestNG station test: it runs under niagaraTest, on a station, not under JUnit.
var stationImport = regexp.MustCompile(`(?m)^\s*import\s+(?:static\s+)?(?:org\.testng|com\.tridium\.testng)\.`)

func isStationTest(file string) bool {
	text, err := os.ReadFile(file)
	code := javasrc.NewFile(file, strings.Split(string(text), "\n")).Stripped()
	return err == nil && stationImport.MatchString(strings.Join(code, "\n"))
}
