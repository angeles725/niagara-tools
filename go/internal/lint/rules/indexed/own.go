package indexed

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

// Own is the types the module being linted declares in its module-include.xml files, by module name. Found is false
// when none was read, and then nothing is judged about the module's own specs (its types may be registered by the
// annotation processor alone). Unread is the module's sources that could not be read (Cannot).
type Own struct {
	Types  map[string]map[string]bool
	Found  bool
	Unread []string
}

var skipDir = map[string]bool{"build": true, "node_modules": true}

var part = regexp.MustCompile(`^(.+)-(rt|ux|wb|se|doc)$`)

// ReadOwn reads every module-include.xml under root (three levels deep), in the directory that holds root and above
// it up to three levels (a root of <part>/src), and in the sibling parts of a part directory (<module>-rt next to
// <module>-wb). The module of a file is the name of its directory without the -rt/-ux/-wb/-se/-doc suffix.
func ReadOwn(root string) Own {
	own := Own{Types: map[string]map[string]bool{}}
	seen := map[string]bool{}
	add := func(dir string) {
		if seen[dir] {
			return
		}
		seen[dir] = true
		path := filepath.Join(dir, "module-include.xml")
		doc, err := xmlsrc.Open(path)
		if err != nil {
			own.Cannot(path, err)
			return
		}
		name := part.ReplaceAllString(filepath.Base(dir), "$1")
		if own.Types[name] == nil {
			own.Types[name] = map[string]bool{}
		}
		own.Found = true
		for _, i := range doc.Find("type") {
			if n, ok := doc.Elements()[i].Attr("name"); ok && n != "" {
				own.Types[name][n] = true
			}
		}
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return own
	}
	_ = filepath.WalkDir(abs, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case d.IsDir() && p != abs && (skipDir[d.Name()] || strings.HasPrefix(d.Name(), ".") || depth(abs, p) > 3):
			return filepath.SkipDir
		case !d.IsDir() && d.Name() == "module-include.xml":
			add(filepath.Dir(p))
		}
		return nil
	})
	dir := abs
	for i := 0; i < 4 && dir != filepath.Dir(dir); i++ {
		add(dir)
		if m := part.FindStringSubmatch(filepath.Base(dir)); m != nil {
			sibs, _ := filepath.Glob(filepath.Join(filepath.Dir(dir), m[1]+"-*"))
			for _, s := range sibs {
				if st, err := os.Stat(s); err == nil && st.IsDir() {
					add(s)
				}
			}
		}
		dir = filepath.Dir(dir)
	}
	return own
}

func depth(root, p string) int {
	return strings.Count(strings.TrimPrefix(p, root), string(filepath.Separator))
}
