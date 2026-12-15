package verifylive

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	moduleXMLPath = "META-INF/module.xml"
	maxModuleXML  = 8 << 20
)

// part is one runtime part of a module as its module.xml declares it.
type part struct {
	name, profile, version string // name is the part's name as the module manager lists it (MyModule-rt)
	module                 string // the module name type specs carry (MyModule)
	types                  []string
}

// stationLoads is false for the parts a station never loads: the workbench and documentation parts.
func (p part) stationLoads() bool { return p.profile != "wb" && p.profile != "doc" }

// parseModuleXML reads the root attributes and the <type> names of a META-INF/module.xml.
func parseModuleXML(data []byte) (part, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var p part
	root := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return part{}, err
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		attr := map[string]string{}
		for _, a := range el.Attr {
			attr[a.Name.Local] = a.Value
		}
		switch {
		case !root && el.Name.Local == "module":
			root = true
			p.profile, p.version = attr["runtimeProfile"], attr["vendorVersion"]
			if p.version == "" {
				p.version = attr["version"]
			}
			p.name, p.module = partName(attr["name"], p.profile), baseName(attr["name"], p.profile)
		case !root:
			return part{}, fmt.Errorf("the root element is <%s>, not <module>", el.Name.Local)
		case el.Name.Local == "type" && attr["name"] != "":
			p.types = append(p.types, attr["name"])
		}
	}
	if !root || p.name == "" {
		return part{}, fmt.Errorf("no <module name=...> root element")
	}
	return p, nil
}

// partName is the name the module manager lists: the module name, plus -profile unless it already ends with it.
func partName(name, profile string) string {
	if profile == "" || strings.HasSuffix(name, "-"+profile) {
		return name
	}
	return name + "-" + profile
}

// baseName is the module name without a runtime profile suffix: the module of its type specs.
func baseName(name, profile string) string {
	if profile != "" {
		return strings.TrimSuffix(name, "-"+profile)
	}
	return name
}

// loadParts reads every --module-xml file and --jar of the command line.
func loadParts(xmls, jars []string) ([]part, error) {
	var parts []part
	for _, path := range xmls {
		data, err := os.ReadFile(path)
		if err == nil && len(data) > maxModuleXML {
			err = fmt.Errorf("over %d bytes", maxModuleXML)
		}
		if err != nil {
			return nil, fmt.Errorf("module.xml %s: %v", path, err)
		}
		p, err := parseModuleXML(data)
		if err != nil {
			return nil, fmt.Errorf("module.xml %s: %v", path, err)
		}
		parts = append(parts, p)
	}
	for _, path := range jars {
		data, err := jarModuleXML(path)
		if err == nil {
			var p part
			if p, err = parseModuleXML(data); err == nil {
				parts = append(parts, p)
				continue
			}
		}
		return nil, fmt.Errorf("jar %s: %v", path, err)
	}
	return parts, nil
}

func jarModuleXML(path string) ([]byte, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != moduleXMLPath {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		data, err := io.ReadAll(io.LimitReader(rc, maxModuleXML+1))
		if err == nil && len(data) > maxModuleXML {
			err = fmt.Errorf("%s is over %d bytes", moduleXMLPath, maxModuleXML)
		}
		return data, err
	}
	return nil, fmt.Errorf("no %s", moduleXMLPath)
}
