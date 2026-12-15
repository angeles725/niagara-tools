// Package pkgoverlap is module-package-overlap: a read-only report over an installation's modules/ directory of
// every Java package that two or more module jars carry, with each pair's module.xml dependency relation. The
// N4 module class loader takes a class from the first dependency that holds it and never loads a later copy of
// the same class name (corpus B1125), so a package in two jars that do not depend on each other is where a
// bundled library or a copied utility is silently shadowed (types/third-party-libraries.md). It reads each
// jar's class entry names and its META-INF/module.xml; it opens nothing for writing.
package pkgoverlap

import (
	"encoding/xml"
	"fmt"
	"path"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/jarversion"
)

// module is one jar: its file name, its module part name and dependencies, and the classes it holds by package.
type module struct {
	jar, name string
	deps      []string
	classes   map[string]map[string]bool // slash package -> class file names
}

// readModule reads the class entry names and module.xml of the jar at file (named jar in the report).
func readModule(file, jar string) (*module, error) {
	r, err := jarversion.Open(file)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	m := &module{jar: jar, name: strings.TrimSuffix(jar, ".jar"), classes: map[string]map[string]bool{}}
	for _, f := range r.File {
		switch n := f.Name; {
		case n == "META-INF/module.xml":
			data, err := jarversion.Read(f)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", n, err)
			}
			m.readXML(data)
		case strings.HasSuffix(n, ".class") && !strings.HasPrefix(n, "META-INF/"):
			if pkg := path.Dir(n); pkg != "." {
				if m.classes[pkg] == nil {
					m.classes[pkg] = map[string]bool{}
				}
				m.classes[pkg][path.Base(n)] = true
			}
		}
	}
	return m, nil
}

// readXML takes the module part name (the name attribute of <module>) and the name of each <dependency>.
func (m *module) readXML(data []byte) {
	d := xml.NewDecoder(strings.NewReader(string(data)))
	d.Strict = false
	for {
		tok, err := d.Token()
		if err != nil {
			return
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		for _, a := range se.Attr {
			switch {
			case se.Name.Local == "module" && a.Name.Local == "name" && a.Value != "":
				m.name = a.Value
			case se.Name.Local == "dependency" && a.Name.Local == "name":
				m.deps = append(m.deps, a.Value)
			}
		}
	}
}
