package puretest

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// siblingJars are the build/libs jars of the parts beside the part dir rt (the other <Mod>-rt|ux|wb
// directories of the module, as build.sh leaves them), in name order. rt's own jar is left out: it holds an
// older build of the very sources being compiled. A wb or ux part's adapters use the rt part's types, so
// without these the compile fails although the module builds (issue #1075).
func siblingJars(rt string) []string {
	self, err := filepath.Abs(rt)
	if err != nil {
		self = rt
	}
	entries, err := os.ReadDir(filepath.Dir(self))
	if err != nil {
		return nil
	}
	var jars []string
	for _, e := range entries {
		dir := filepath.Join(filepath.Dir(self), e.Name())
		if !e.IsDir() || dir == self {
			continue
		}
		found, _ := filepath.Glob(dir + "/build/libs/*.jar")
		jars = append(jars, found...)
	}
	sort.Strings(jars)
	return jars
}

// homeExtensions are the entries of homeExtJars present under home as regular files (a symlink or a directory
// is left out), in that order. A real Niagara home keeps nre.jar (the @NiagaraType annotations) and the servlet
// API in bin/ext, not in modules/; only these two named jars are taken, never the whole directory.
func homeExtensions(home string) []string {
	for _, dir := range []string{"bin", "bin/ext"} {
		if info, err := os.Lstat(home + "/" + dir); err != nil || !info.IsDir() {
			return nil
		}
	}
	var found []string
	for _, rel := range homeExtJars {
		if info, err := os.Lstat(home + "/" + rel); err == nil && info.Mode().IsRegular() {
			found = append(found, rel)
		}
	}
	return found
}

// adapterClassPath is the -cp value of the adapter compile: the jars of modules (<home>/modules or its local copy),
// then the sibling jars, then the present home extensions (paths relative to home).
func adapterClassPath(modules, home string, siblings, extensions []string) string {
	entries := append([]string{modules + allJars}, siblings...)
	for _, rel := range extensions {
		entries = append(entries, home+"/"+rel)
	}
	return strings.Join(entries, string(os.PathListSeparator))
}

// classPathNote names what the class path held, for a compile error.
func classPathNote(siblings, extensions []string) string {
	note := "class path NIAGARA_HOME/modules and the sibling part jars (none built yet)"
	if len(siblings) > 0 {
		note = "class path NIAGARA_HOME/modules and the sibling part jars " + strings.Join(siblings, ", ")
	}
	if len(extensions) == 0 {
		return note
	}
	named := make([]string, len(extensions))
	for i, rel := range extensions {
		named[i] = homeEnv + "/" + rel
	}
	return note + ", then " + strings.Join(named, ", ")
}

// siblingRtSources is the src/ of the <Mod>-rt part beside a <Mod>-ux or <Mod>-wb part dir, "" for any other
// part or when the -rt part has no src/. A ux or wb pure test that uses a pure class of the rt part (a model
// both read) compiles only with it on the source path (retro wymx-planta3-module Δ2).
func siblingRtSources(part string) string {
	for _, suffix := range []string{"-ux", "-wb"} {
		if mod, ok := strings.CutSuffix(part, suffix); ok && mod != "" && !strings.HasSuffix(mod, "/") {
			if src := mod + "-rt/" + mainSources; lint.IsDir(src) {
				return src
			}
		}
	}
	return ""
}
