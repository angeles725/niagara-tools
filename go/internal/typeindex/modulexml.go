package typeindex

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
)

// moduleXML is META-INF/module.xml, the parts the index keeps.
type moduleXML struct {
	Name     string `xml:"name,attr"`
	Module   string `xml:"moduleName,attr"`
	Vendor   string `xml:"vendor,attr"`
	Version  string `xml:"vendorVersion,attr"`
	Profile  string `xml:"runtimeProfile,attr"`
	Depends  []dep  `xml:"dependencies>dependency"`
	TypeList []typ  `xml:"types>type"`
}

type dep struct {
	Name    string `xml:"name,attr"`
	Version string `xml:"vendorVersion,attr"`
}

type typ struct {
	Name  string `xml:"name,attr"`
	Class string `xml:"class,attr"`
}

// moduleName is the module of a module.xml: moduleName, else name without its -rt/-ux/-wb/-se/-doc profile suffix.
func (m moduleXML) moduleName() string {
	if m.Module != "" {
		return m.Module
	}
	if i := strings.LastIndexByte(m.Name, '-'); i > 0 {
		return m.Name[:i]
	}
	return m.Name
}

// readModules adds the modules and types of every modules/*.jar of home to x. A jar with no module.xml (a doc or
// resource jar) is skipped; an unreadable jar or a malformed module.xml is an error, and so is an install with no
// module.xml at all.
func readModules(home string, x *Index) error {
	jars, err := filepath.Glob(filepath.Join(home, "modules", "*.jar"))
	if err != nil {
		return err
	}
	sort.Strings(jars)
	found := 0
	for _, jar := range jars {
		data, ok, err := jarEntry(jar, "META-INF/module.xml")
		if err != nil {
			return fmt.Errorf("%s: %v", jar, err)
		}
		if !ok {
			continue
		}
		var m moduleXML
		if err := xml.Unmarshal(data, &m); err != nil {
			return fmt.Errorf("%s: META-INF/module.xml: %v", jar, err)
		}
		found++
		name := m.moduleName()
		mod := Module{Vendor: m.Vendor, Version: m.Version, Profile: m.Profile}
		for _, d := range m.Depends {
			if mod.Depends == nil {
				mod.Depends = map[string]string{}
			}
			mod.Depends[d.Name] = d.Version
		}
		x.Modules[name] = mod
		keys, err := jarLexicon(jar, m)
		if err != nil {
			return fmt.Errorf("%s: %v", jar, err)
		}
		if len(keys) > 0 {
			x.Lexicon[name] = append(x.Lexicon[name], keys...)
		}
		for _, t := range m.TypeList {
			x.Types[name+":"+t.Name] = t.Class
		}
	}
	if found == 0 {
		return fmt.Errorf("no META-INF/module.xml in any jar under %s", filepath.Join(home, "modules"))
	}
	return nil
}

// jarEntry reads one entry of a zip; ok is false when it has none.
func jarEntry(path, name string) ([]byte, bool, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, false, err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, false, err
		}
		defer rc.Close()
		data, err := io.ReadAll(rc)
		return data, err == nil, err
	}
	return nil, false, nil
}

// version is the install's version: baja's vendorVersion, else the first module's that has one.
func version(x *Index) string {
	if v := x.Modules["baja"].Version; v != "" {
		return v
	}
	var names []string
	for n := range x.Modules {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if v := x.Modules[n].Version; v != "" {
			return v
		}
	}
	return ""
}
