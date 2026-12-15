package stubcompile

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// preamblePackages are imported on demand by every snippet: guides show code without its imports. The JDK packages
// are always there; of the Baja ones, a package the stubs do not have is left out (importing a missing package is
// itself an error). Any other Baja type is imported by name when exactly one stub has it (see NameIndex.Imports).
var preamblePackages = []string{"java.util", "java.util.concurrent", "java.util.concurrent.atomic",
	"java.util.function", "java.util.logging", "java.util.regex", "java.io", "java.net", "java.nio.file",
	"java.nio.charset", "java.security", "javax.baja.sys", "javax.baja.util", "javax.baja.nre.annotations",
	"javax.baja.naming", "javax.baja.status"}

// Preamble is the import block for stubs rooted at src.
func Preamble(src string) string {
	var b strings.Builder
	for _, p := range preamblePackages {
		if strings.HasPrefix(p, "java.") {
			b.WriteString("import " + p + ".*;\n")
		} else if st, err := os.Stat(filepath.Join(src, filepath.FromSlash(strings.ReplaceAll(p, ".", "/")))); err == nil &&
			st.IsDir() {
			b.WriteString("import " + p + ".*;\n")
		}
	}
	return b.String()
}

var (
	typeRE = regexp.MustCompile(`(?m)^(?:@\w+(?:\([^)]*\))?[ \t]+)*((?:(?:public|protected|private|abstract|final|` +
		`static|strictfp)[ \t]+)*)(class|interface|enum|@interface)[ \t]+(\w+)`)
	pkgRE    = regexp.MustCompile(`(?m)^package\s+([\w.]+)\s*;[ \t]*\n?`)
	importRE = regexp.MustCompile(`(?m)^import\s+[^;\n]+;[ \t]*\n?`)
)

// Source is one Java file a snippet becomes.
type Source struct {
	Path string // relative path under the batch directory
	Text string
	FQNs []string // the top-level types it declares, to keep two files of one batch from clashing
}

// Variants returns the files a snippet may compile as, in the order to try them: a snippet that declares a type is
// one compilation unit; any other is tried as class members first, then as the statements of a method.
func Variants(sn Snippet, id int, preamble string) []Source {
	body := sn.Text
	pkg := fmt.Sprintf("stubsnip.s%d", id)
	if m := pkgRE.FindStringSubmatch(body); m != nil {
		pkg = m[1]
		body = pkgRE.ReplaceAllString(body, "")
	}
	imports := strings.Join(importRE.FindAllString(body, -1), "")
	body = importRE.ReplaceAllString(body, "")
	head := "package " + pkg + ";\n" + preamble + imports
	if ms := typeRE.FindAllStringSubmatch(body, -1); ms != nil {
		return []Source{unit(pkg, head+demote(body), ms)}
	}
	name := fmt.Sprintf("Snip%d", id)
	one := func(text string) Source {
		path := strings.ReplaceAll(pkg, ".", "/") + "/" + name + ".java"
		return Source{Path: path, Text: text, FQNs: []string{pkg + "." + name}}
	}
	return []Source{
		one(head + "public class " + name + " {\n" + body + "\n}\n"),
		one(head + "public class " + name + " {\nvoid m() throws Throwable {\n" + body + "\n}\n}\n"),
	}
}

// unit names the file of a snippet that declares types: the first public one gives the file name.
func unit(pkg, text string, ms [][]string) Source {
	file := "Snippet"
	var fqns []string
	for _, m := range ms {
		fqns = append(fqns, pkg+"."+m[3])
		if file == "Snippet" && strings.Contains(m[1], "public") {
			file = m[3]
		}
	}
	return Source{Path: strings.ReplaceAll(pkg, ".", "/") + "/" + file + ".java", Text: text, FQNs: fqns}
}

// demote drops `public` from every top-level type but the first public one: a file holds one.
func demote(body string) string {
	seen := false
	return typeRE.ReplaceAllStringFunc(body, func(decl string) string {
		if !regexp.MustCompile(`\bpublic\b`).MatchString(decl) {
			return decl
		}
		if !seen {
			seen = true
			return decl
		}
		return strings.Replace(decl, "public ", "", 1)
	})
}
