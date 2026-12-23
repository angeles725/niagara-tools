package thirdpartyjar

import (
	"archive/zip"
	"bytes"
	"path"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/jarversion"
	"github.com/angeles725/niagara-tools/go/internal/thirdparty"
)

// maxText bounds the size of a pom.xml or a licence entry that is read.
const maxText = 256 << 10

// Placeholder is the text a scaffold leaves where a library's licence goes.
const Placeholder = "REPLACE THIS FILE"

// Placeholders are the licence entries of the jar at p that still hold Placeholder.
func Placeholders(p string) ([]string, error) {
	f, err := inspect(p, nil)
	if err == nil {
		err = f.unread
	}
	if err != nil {
		return nil, err
	}
	return f.placeholders, nil
}

// group is what one package root of a jar holds.
type group struct {
	classes int    // class entries (multi-release copies are not counted)
	high    int    // classes above Java 8
	first   string // the first of them
	major   int    // and its major version
}

// facts is what a jar says about its libraries.
type facts struct {
	third    map[string]*group // third-party package roots; own code is not in it
	ownCode  group             // the module's own classes and Niagara's
	own      map[string]bool   // the module's own package bases (slash form)
	module   string            // the module a <module>-<profile>.jar belongs to, else ""
	licFiles bool              // a LICENSE or NOTICE entry in the jar root, META-INF/ or META-INF/licenses/
	licensed map[string]bool   // slash maven groups whose pom.xml has a <licenses> block
	unread   error             // the first entry that could not be read

	placeholders []string // the licence entries that still hold Placeholder
}

func isLicenceEntry(name string) bool {
	dir, base := path.Split(name)
	switch strings.TrimSuffix(dir, "/") {
	case "", "META-INF", "META-INF/licenses", "META-INF/license":
		return thirdparty.LicenceFile(base)
	}
	return false
}

// inspect reads the jar at p; own are the extra own packages (slash form) the caller names.
func inspect(p string, own []string) (*facts, error) {
	r, err := jarversion.Open(p)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	names, first := jarversion.Index(r)
	f := &facts{third: map[string]*group{}, own: map[string]bool{}, licensed: map[string]bool{}, module: moduleOf(p)}
	for _, o := range own {
		f.own[o] = true
	}
	for _, n := range []string{"META-INF/module.xml", "module.xml"} {
		if zf, ok := first[n]; ok {
			if data, err := jarversion.Read(zf); err == nil {
				for _, pkg := range typeClasses(data) {
					f.own[ownBase(pkg)] = true
				}
			}
		}
	}
	for _, n := range names {
		switch {
		case strings.HasPrefix(n, "META-INF/versions/"):
		case path.Base(n) == "module-info.class":
			// a Java 9 module descriptor is never loaded as a class by a Java 8 VM
		case strings.HasSuffix(n, ".class"):
			f.addClass(n, first[n])
		case isLicenceEntry(n):
			f.addLicence(n, first[n])
		case strings.HasPrefix(n, "META-INF/maven/") && strings.HasSuffix(n, "/pom.xml"):
			f.addPom(n, first[n])
		}
	}
	return f, nil
}

func (f *facts) isOwn(pkg string) bool {
	for _, o := range niagaraOwn {
		if under(pkg, o) {
			return true
		}
	}
	for o := range f.own {
		if under(pkg, o) {
			return true
		}
	}
	seg := strings.Split(pkg, "/") // a library declares no type: <tld>/<vendor>/<module> is its own package
	return f.module != "" && len(seg) > 2 && strings.EqualFold(seg[2], f.module)
}

// addClass counts one class entry under its root and reads its major version.
func (f *facts) addClass(name string, zf *zip.File) {
	pkg := path.Dir(name)
	g := &f.ownCode
	if pkg != "." && !f.isOwn(pkg) {
		root := rootOf(pkg)
		if f.third[root] == nil {
			f.third[root] = &group{}
		}
		g = f.third[root]
	}
	g.classes++
	head, err := jarversion.Head(zf)
	if err != nil {
		if f.unread == nil {
			f.unread = err
		}
		return
	}
	if major, ok := jarversion.ClassMajor(head); ok && jarversion.AboveJava8(major) {
		// Mutation: TPJ-major -- dropping the > 52 test lets a Java 9+ library through to UnsupportedClassVersionError
		if g.high == 0 {
			g.first, g.major = name, major
		}
		g.high++
	}
}

// addLicence records a licence entry, and that it is no licence when it is the scaffold's placeholder.
func (f *facts) addLicence(name string, zf *zip.File) {
	f.licFiles = true
	if zf.UncompressedSize64 > maxText {
		return
	}
	data, err := jarversion.Read(zf)
	switch {
	case err != nil && f.unread == nil:
		f.unread = err
	case bytes.Contains(data, []byte(Placeholder)):
		f.placeholders = append(f.placeholders, name)
	}
}

// addPom records the maven group of a pom.xml that has a <licenses> block.
func (f *facts) addPom(name string, zf *zip.File) {
	if zf.UncompressedSize64 > maxText {
		return
	}
	data, err := jarversion.Read(zf)
	if err != nil {
		return
	}
	if strings.Contains(string(data), "<license>") || strings.Contains(string(data), "<licenses>") {
		group := strings.Split(strings.TrimPrefix(name, "META-INF/maven/"), "/")[0]
		f.licensed[strings.ReplaceAll(group, ".", "/")] = true
	}
}

// covered reports whether the third-party root has licence evidence: a licensed pom of its group, or a licence file.
func (f *facts) covered(root string) bool {
	if f.licFiles {
		return true
	}
	for g := range f.licensed {
		if under(g, root) || under(root, g) {
			return true
		}
	}
	return false
}
