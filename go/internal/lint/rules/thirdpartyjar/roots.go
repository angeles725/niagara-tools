package thirdpartyjar

import (
	"encoding/xml"
	"path"
	"slices"
	"strings"
)

// domainRoots are the first package segments after which the library is named by three segments
// (org/apache/commons, com/fasterxml/jackson); any other package (okhttp3, kotlin, okio) is named by its first.
var domainRoots = map[string]bool{
	"com": true, "org": true, "net": true, "io": true, "edu": true, "de": true, "ch": true, "dev": true,
	"me": true, "co": true,
}

// rootOf is the third-party package root of a slash package: its first three segments under a reverse-domain
// start, else its first segment.
func rootOf(pkg string) string {
	seg := strings.Split(pkg, "/")
	n := 1
	if domainRoots[seg[0]] {
		n = 3
	}
	if n > len(seg) {
		n = len(seg)
	}
	return strings.Join(seg[:n], "/")
}

// under reports whether slash path p is prefix or lies below it.
func under(p, prefix string) bool { return p == prefix || strings.HasPrefix(p, prefix+"/") }

// moduleOf is the module name of a <module>-<profile>.jar, "" for any other jar.
func moduleOf(jar string) string {
	name, profile, ok := strings.Cut(strings.TrimSuffix(path.Base(jar), ".jar"), "-")
	if !ok || !slices.Contains([]string{"rt", "ux", "wb", "se"}, profile) {
		return ""
	}
	return name
}

// ownBase is the module's package base of a slash package: its first three segments (com/acme/mymodule), the
// directory a relocated library sits under (com/acme/mymodule/shaded/...).
func ownBase(pkg string) string {
	seg := strings.Split(pkg, "/")
	if len(seg) > 3 {
		seg = seg[:3]
	}
	return strings.Join(seg, "/")
}

// typeClasses are the class attributes of the <type> elements of a module.xml, as slash packages.
func typeClasses(data []byte) []string {
	var out []string
	d := xml.NewDecoder(strings.NewReader(string(data)))
	d.Strict = false
	for {
		tok, err := d.Token()
		if err != nil {
			return out
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "type" {
			continue
		}
		for _, a := range se.Attr {
			if a.Name.Local == "class" && strings.Contains(a.Value, ".") {
				cls := strings.ReplaceAll(a.Value, ".", "/")
				out = append(out, cls[:strings.LastIndex(cls, "/")])
			}
		}
	}
}
