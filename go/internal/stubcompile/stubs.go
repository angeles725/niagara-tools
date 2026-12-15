package stubcompile

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// FindStubs returns the stubs directory to use: dir when given, else <root>/<version>, else the newest version
// under root. ok is false when there is no src directory holding stubs there.
func FindStubs(dir, root, version string) (string, bool) {
	if dir == "" {
		if version != "" {
			dir = filepath.Join(root, version)
		} else {
			dir = newest(root)
		}
	}
	entries, err := os.ReadDir(filepath.Join(dir, "src"))
	return dir, dir != "" && err == nil && len(entries) > 0
}

func newest(root string) string {
	entries, _ := os.ReadDir(root)
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return filepath.Join(root, names[len(names)-1])
}

// Classpath is the jars the stubs refer to: stub-gen's classpath.txt (the install's own libraries such as the
// servlet API), KIT_STUB_CLASSPATH, and the JUnit 4.13.2 jar run-pure-test already needs under ~/.gradle (or
// KIT_JUNIT_JAR). missing names what could not be found.
func Classpath(stubs string, getenv func(string) string) (cp []string, missing string) {
	if b, err := os.ReadFile(filepath.Join(stubs, "classpath.txt")); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				cp = append(cp, l)
			}
		}
	}
	if extra := getenv("KIT_STUB_CLASSPATH"); extra != "" {
		cp = append(cp, filepath.SplitList(extra)...)
	}
	junit := getenv("KIT_JUNIT_JAR")
	if junit == "" {
		junit = gradleJar(getenv, "junit/junit/4.13.2", "junit-4.13.2.jar")
	}
	if junit == "" {
		return cp, "junit-4.13.2.jar (set KIT_JUNIT_JAR, or run one gradle build to fetch it into ~/.gradle)"
	}
	cp = append(cp, junit)
	if h := gradleJar(getenv, "org.hamcrest/hamcrest-core/1.3", "hamcrest-core-1.3.jar"); h != "" {
		cp = append(cp, h)
	}
	return cp, ""
}

func gradleJar(getenv func(string) string, dir, name string) string {
	home := getenv("GRADLE_USER_HOME")
	if home == "" {
		h, _ := os.UserHomeDir()
		home = filepath.Join(h, ".gradle")
	}
	hits, _ := filepath.Glob(filepath.Join(home, "caches", "modules-2", "files-2.1", dir, "*", name))
	if len(hits) == 0 {
		return ""
	}
	return hits[0]
}

// StubsRoot is the cache directory the stubs live under, outside any repository.
func StubsRoot(s cli.Stdio) string {
	if d := s.Env("KIT_STUBS_ROOT"); d != "" {
		return d
	}
	if d := s.Env("XDG_CACHE_HOME"); d != "" {
		return filepath.Join(d, "niagara-tools", "stubs")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "niagara-tools", "stubs")
}
