package quickref

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/scaffoldmodule"
)

// The sample module the card's tree is read from; the card shows these as placeholders.
const (
	sampleModule = "ModuleA"
	sampleVendor = "Acme"
)

// boilerplate is what a scaffold emits that nobody edits first.
var boilerplate = []string{"gradle/wrapper/", "gradlew", ".gitignore"}

// tree is the files a scaffold emits, relative to the module root, with the sample names turned to placeholders.
type tree []string

// scaffoldTree runs scaffold-module for type typ into a temporary directory and lists what it emitted.
func scaffoldTree(kit, typ string) (tree, error) {
	tmp, err := os.MkdirTemp("", "quickref-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	var out, errb strings.Builder
	s := cli.Stdio{Out: &out, Err: &errb, Getenv: func(n string) string {
		if n == scaffoldmodule.ToolbeltEnv {
			return kit + "/toolbelt"
		}
		return ""
	}}
	if code := scaffoldmodule.Main([]string{sampleModule, tmp, "--vendor", sampleVendor, "--type", typ}, s); code != 0 {
		return nil, fmt.Errorf("scaffold-module --type %s: exit %d: %s", typ, code, errb.String())
	}
	root := filepath.Join(tmp, sampleModule)
	var files tree
	err = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		files = append(files, placeholders(filepath.ToSlash(rel)))
		return nil
	})
	sort.Strings(files)
	return files, err
}

func placeholders(s string) string {
	s = strings.ReplaceAll(s, sampleModule, "<Module>")
	return strings.ReplaceAll(s, "/"+strings.ToLower(sampleVendor)+"/", "/<vendor>/")
}

// parts are the part suffixes (rt, ux, wb) the tree holds, in that order. A part is a directory of the module's
// group named <Module>[<Suffix>]-<part>: a scaffold with a second module in the group (third-party's
// <Module>Consumer-rt) adds no new part, but its parts count too.
func (t tree) parts() []string {
	var out []string
	for _, p := range []string{"rt", "ux", "wb"} {
		for _, f := range t {
			if hasPart(f, p) {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

// hasPart reports whether f is a file of a <Module>*-<part> directory below <Module>/.
func hasPart(f, part string) bool {
	rest, ok := strings.CutPrefix(f, "<Module>/<Module>")
	if !ok {
		return false
	}
	dir, _, found := strings.Cut(rest, "/")
	return found && strings.HasSuffix(dir, "-"+part)
}

// groups lists the files to touch, one line per directory; a station-test directory (srcTest) and the browser
// assets (src/rc) are one line each, with their file count.
func (t tree) groups(only string) []string {
	dirs, order := map[string][]string{}, []string{}
	for _, f := range t {
		if skip(f, only) {
			continue
		}
		dir, name := filepath.ToSlash(filepath.Dir(f)), filepath.Base(f)
		if root := collapseRoot(dir); root != "" {
			dir, name = root, strings.TrimPrefix(f, root+"/")
		}
		if _, seen := dirs[dir]; !seen {
			order = append(order, dir)
		}
		dirs[dir] = append(dirs[dir], name)
	}
	var out []string
	for _, d := range order {
		out = append(out, group(d, dirs[d]))
	}
	return out
}

// collapseRoot is the directory a file of dir is listed under: a Java package tree is one line, from its first
// package below com/<vendor> (the module's own: <Module>, or <Module>Consumer in a second module); srcTest and the
// browser assets are one line each.
func collapseRoot(dir string) string {
	for _, m := range []string{"/srcTest", "/src/rc"} {
		if i := strings.Index(dir, m); i >= 0 {
			return dir[:i+len(m)]
		}
	}
	const pkg = "/src/com/<vendor>/<Module>"
	if i := strings.Index(dir, pkg); i >= 0 {
		end := i + len(pkg)
		if j := strings.Index(dir[end:], "/"); j >= 0 {
			end += j
		} else {
			end = len(dir)
		}
		return dir[:end]
	}
	return ""
}

func skip(f, only string) bool {
	for _, b := range boilerplate {
		if strings.HasPrefix(f, b) {
			return true
		}
	}
	return only != "" && strings.HasPrefix(f, "<Module>/") && !strings.HasPrefix(f, "<Module>/<Module>-"+only+"/")
}

// plural is noun, with an s unless n is 1.
func plural(n int, noun string) string {
	if n == 1 {
		return noun
	}
	return noun + "s"
}

// group is one list line: the directory and as many file names as fit in the card's width.
func group(dir string, names []string) string {
	head := "- `" + dir + "/` — "
	if dir == "." {
		head = "- the root — "
	}
	if strings.HasSuffix(dir, "/srcTest") || strings.HasSuffix(dir, "/src/rc") {
		return fmt.Sprintf("%s%d %s", head, len(names), plural(len(names), "file"))
	}
	line := head
	for i, n := range names {
		next := line + n
		if i > 0 {
			next = line + ", " + n
		}
		if len([]rune(next)) > width-14 && i > 0 {
			return fmt.Sprintf("%s (+%d more)", line, len(names)-i)
		}
		line = next
	}
	return line
}
