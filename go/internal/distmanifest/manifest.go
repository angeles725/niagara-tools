package distmanifest

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
)

// Element and attribute names are CODE-DERIVED, not read from a real backup .dist (Niagara 4.14.0.162):
//   root <dist name vendor version hostId licenseMode noRunningApp|noStation reboot reversibleEncodingValidator ...>
//     DistributionManifest.java:44-48, :71-142, :263-270; BundleManifest.java:60-125
//   <fileHandling><dir name replace clean/> <file name replace/> <remove name/></fileHandling>
//     BundleManifest.java:166-180, :199-218; the backup adds ~stations and ~lexicon as clean dirs, BBackupService.java:779-780
//   <dependencies> children os|vm|arch|model|brand|nre|app|dependency|part, attributes name vendor vendorVersion|version
//     rel solvers installable: BDependency.java:206-258 (write), :261-326 (read; "version" is the fallback of "vendorVersion")
//   <platformUsers adminGroup><user name description passwordHash/></platformUsers>: DistributionManifest.java:449-458
// Only the count of <user> is kept; passwordHash and the validator value are never stored.

const maxDepth = 64

// Dep is one <dependencies> child: Kind is the element name (module for <dependency>), Rel defaults to minimum.
type Dep struct{ Kind, Name, Vendor, Version, Rel string }

// Rule is one <fileHandling> child (Kind dir, file or remove).
type Rule struct {
	Kind, Name, Replace string
	Clean               bool
}

// Manifest is what the report reads of dist.xml.
type Manifest struct {
	Name, Vendor, Version, HostID, LicenseMode string
	NoRunningApp, Reboot, HasValidator         bool
	Accounts                                   int
	Deps                                       []Dep
	Rules                                      []Rule
}

type node struct {
	name  string
	attrs map[string]string
	kids  []*node
}

func (n *node) attr(k string) string { return n.attrs[k] }

func (n *node) flag(k string) bool { return n.attrs[k] == "true" }

// Parse reads a dist.xml. Entities are never expanded and nothing is fetched.
func Parse(b []byte) (Manifest, error) {
	root, err := parseTree(b)
	if err != nil {
		return Manifest{}, fmt.Errorf("%s is not readable XML: %v", ManifestPath, err)
	}
	if root.name != "dist" {
		return Manifest{}, fmt.Errorf("%s root element is <%s>, not <dist>", ManifestPath, root.name)
	}
	m := Manifest{
		Name: root.attr("name"), Vendor: root.attr("vendor"), Version: root.attr("version"),
		HostID: root.attr("hostId"), LicenseMode: root.attr("licenseMode"), Reboot: root.flag("reboot"),
		NoRunningApp: root.flag("noRunningApp") || (root.attrs["noRunningApp"] == "" && root.flag("noStation")),
		HasValidator: root.attr("reversibleEncodingValidator") != "",
	}
	for _, k := range root.kids {
		switch k.name {
		case "dependencies":
			for _, d := range k.kids {
				m.addDep(d)
			}
		case "fileHandling":
			for _, r := range k.kids {
				m.Rules = append(m.Rules, Rule{Kind: r.name, Name: r.attr("name"), Replace: r.attr("replace"), Clean: r.flag("clean")})
			}
		case "platformUsers":
			for _, u := range k.kids {
				if u.name == "user" {
					m.Accounts++
				}
			}
		}
	}
	return m, nil
}

func (m *Manifest) addDep(n *node) {
	kind := n.name
	switch kind {
	case "dependency", "module":
		kind = "module"
	case "os", "vm", "arch", "model", "brand", "nre", "app":
	default:
		if n.attr("name") == "" {
			return
		}
		kind = "part"
	}
	d := Dep{Kind: kind, Name: n.attr("name"), Vendor: n.attr("vendor"), Version: n.attr("vendorVersion"), Rel: n.attr("rel")}
	if d.Version == "" {
		d.Version = n.attr("version")
	}
	if d.Rel == "" {
		d.Rel = "minimum"
	}
	m.Deps = append(m.Deps, d)
}

// TargetOS is the <os> dependency: the manifest has no other target-OS field (BBackupService.java:831-834).
func (m Manifest) TargetOS() (Dep, bool) {
	for _, d := range m.Deps {
		if d.Kind == "os" {
			return d, true
		}
	}
	return Dep{}, false
}

// CleanDirs are the <dir> rules marked clean: the installer empties them before it copies.
func (m Manifest) CleanDirs() []string {
	var out []string
	for _, r := range m.Rules {
		if r.Kind == "dir" && r.Clean {
			out = append(out, r.Name)
		}
	}
	return out
}

func parseTree(b []byte) (*node, error) {
	d := xml.NewDecoder(bytes.NewReader(b))
	var root *node
	var stack []*node
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &node{name: t.Name.Local, attrs: map[string]string{}}
			for _, a := range t.Attr {
				n.attrs[a.Name.Local] = a.Value
			}
			switch {
			case len(stack) >= maxDepth:
				return nil, fmt.Errorf("elements nested deeper than %d", maxDepth)
			case len(stack) > 0:
				p := stack[len(stack)-1]
				p.kids = append(p.kids, n)
			case root != nil:
				return nil, errors.New("more than one root element")
			default:
				root = n
			}
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		}
	}
	if root == nil || len(stack) != 0 {
		return nil, errors.New("no complete root element")
	}
	return root, nil
}
