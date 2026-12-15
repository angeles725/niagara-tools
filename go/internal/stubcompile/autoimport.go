package stubcompile

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// NameIndex maps a simple type name to the packages of the stubs that declare a top-level type of that name.
type NameIndex map[string][]string

// IndexStubs reads the names of the stub sources (the file names are the type names) under src.
func IndexStubs(src string) NameIndex {
	ix := NameIndex{}
	_ = filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".java") {
			return nil
		}
		rel, _ := filepath.Rel(src, filepath.Dir(p))
		ix[strings.TrimSuffix(d.Name(), ".java")] = append(ix[strings.TrimSuffix(d.Name(), ".java")],
			strings.ReplaceAll(filepath.ToSlash(rel), "/", "."))
		return nil
	})
	return ix
}

var (
	wordRE     = regexp.MustCompile(`\b[A-Z][A-Za-z0-9_]*\b`)
	declaredRE = regexp.MustCompile(`\b(?:class|interface|enum)\s+([A-Za-z_]\w*)`)
	importedRE = regexp.MustCompile(`(?m)^import\s+(?:static\s+)?[\w.]*\.(\w+)\s*;`)
)

// WithoutJDK returns the index without the third-party stubs of a name the JDK packages of the preamble already
// supply: a single-type import would shadow it (a stub library's own IOException or Arrays), where the guide means
// java.io's. r.Probe asks javac which of the names the texts use it resolves with the JDK imports alone.
func (ix NameIndex) WithoutJDK(r *Runner, texts []string) (NameIndex, error) {
	seen := map[string]bool{}
	var names []string
	for _, t := range texts {
		for _, w := range wordRE.FindAllString(t, -1) {
			if len(ix[w]) > 0 && !seen[w] {
				seen[w], names = true, append(names, w)
			}
		}
	}
	sort.Strings(names)
	missing, err := r.Probe(names)
	if err != nil {
		return nil, err
	}
	out := NameIndex{}
	for n, pkgs := range ix {
		for _, p := range pkgs {
			// a javax.baja class of the JDK's name (Queue) still wins: the preamble imports both packages on demand
			if !seen[n] || missing[n] || strings.HasPrefix(p, "javax.baja.") {
				out[n] = append(out[n], p)
			}
		}
	}
	return out, nil
}

// Imports returns the single-type imports a snippet needs and omits. Guides show code without its imports; the stubs
// say where each Baja type lives. A name is imported when exactly one stub package has it, or exactly one of the
// javax.baja packages does; a name the snippet declares or imports itself, one no stub has (an invented class) and an
// ambiguous one are left alone, so they keep failing.
func (ix NameIndex) Imports(text string) string {
	declared := map[string]bool{}
	for _, m := range declaredRE.FindAllStringSubmatch(text, -1) {
		declared[m[1]] = true
	}
	for _, m := range importedRE.FindAllStringSubmatch(text, -1) {
		declared[m[1]] = true // the snippet's own import wins
	}
	seen := map[string]bool{}
	var lines []string
	for _, w := range wordRE.FindAllString(text, -1) {
		if seen[w] || declared[w] {
			continue
		}
		seen[w] = true
		if pkg := pickPackage(ix[w]); pkg != "" {
			lines = append(lines, "import "+pkg+"."+w+";\n")
		}
	}
	sort.Strings(lines)
	return strings.Join(lines, "")
}

func pickPackage(pkgs []string) string {
	if len(pkgs) == 1 {
		return pkgs[0]
	}
	pick := ""
	for _, p := range pkgs {
		if strings.HasPrefix(p, "javax.baja.") {
			if pick != "" {
				return ""
			}
			pick = p
		}
	}
	return pick
}
