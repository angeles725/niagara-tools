package bqllex

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// jars are the three files the tokenizer needs on the classpath, in order, and where each is looked for under the
// install (the first that exists wins).
var jars = []struct {
	name string
	at   []string
}{
	{"bql-rt.jar", []string{"modules"}},
	{"baja.jar", []string{"modules"}},
	{"nre.jar", []string{"bin/ext", "modules", "lib", "bin"}},
}

// classpath is the install's jars; an error names the first one it cannot find (exit 3).
func classpath(home string) ([]string, error) {
	if home == "" {
		return nil, fmt.Errorf("no Niagara install: pass --niagara-home <dir> or set NIAGARA_HOME")
	}
	var out []string
	for _, j := range jars {
		found := ""
		for _, d := range j.at {
			if p := filepath.Join(home, d, j.name); isFile(p) {
				found = p
				break
			}
		}
		if found == "" {
			return nil, fmt.Errorf("no %s under %s (looked in %s): not a Niagara install",
				filepath.Join(j.at[0], j.name), home, strings.Join(j.at, ", "))
		}
		out = append(out, found)
	}
	return out, nil
}

func isFile(p string) bool { st, err := os.Stat(p); return err == nil && !st.IsDir() }

// jvm finds java and javac: JAVA_HOME/bin first, then PATH. The install's own jre is not used (on a Windows
// install it is a .exe a WSL or Linux shell cannot hand a classpath to).
func jvm(javaHome string) (java, javac string, err error) {
	find := func(name string) string {
		if javaHome != "" && isFile(filepath.Join(javaHome, "bin", name)) {
			return filepath.Join(javaHome, "bin", name)
		}
		p, _ := exec.LookPath(name)
		return p
	}
	if java, javac = find("java"), find("javac"); java == "" {
		return "", "", fmt.Errorf("no java: put a JDK 8 or later on PATH or set JAVA_HOME")
	}
	if javac == "" {
		return "", "", fmt.Errorf("no javac: the helper class is compiled once, so a JDK (not a JRE) is needed")
	}
	return java, javac, nil
}
