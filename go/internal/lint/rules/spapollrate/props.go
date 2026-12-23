package spapollrate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/angeles725/niagara-tools/go/internal/jssrc"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// The kit's dashboards keep their timing in one config object (`pollMs: 5000` in config.js) and read it as
// `cfg.pollMs` (types/dashboard.md, "One timing config object"), so a delay written that way is read from the
// object-literal property of that name in the part's rc/ files. A name with one value across them is read; a name
// with none, or with two different values, stays "interval not readable": the lint never picks one.

var (
	propsMu    sync.Mutex
	propsCache = map[string]props{}
)

// props is what the property search of one rc/ folder read, and the first file or folder it could not.
type props struct {
	vals   map[string][]float64
	unread error
}

// skipDir are the directories whose files are not the module's own timing.
var skipDir = map[string]bool{"node_modules": true, "build": true, "vendor": true}

// rcRoot is the directory whose files the property search reads: the nearest ancestor named rc, else the file's own.
func rcRoot(path string) string {
	dir := filepath.Dir(path)
	for d := dir; d != filepath.Dir(d); d = filepath.Dir(d) {
		if filepath.Base(d) == "rc" {
			return d
		}
	}
	return dir
}

// siblingProps returns the numeric object-literal properties of the .js files and the <script> text of the .html
// files under the root of path, as name -> every distinct value, and an error for a file or folder that exists
// and could not be read: the root below rc/ that is linted does not scan all of rc/.
func siblingProps(path string) (map[string][]float64, error) {
	root := rcRoot(path)
	propsMu.Lock()
	defer propsMu.Unlock()
	if p, ok := propsCache[root]; ok {
		return p.vals, p.unread
	}
	out := map[string][]float64{}
	var unread error
	cannot := func(p string, err error) {
		if unread == nil && !errors.Is(err, fs.ErrNotExist) {
			unread = fmt.Errorf("cannot read %s: %s", p, strerror.Text(err))
		}
	}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			cannot(p, err)
			return nil
		case d.IsDir():
			if skipDir[d.Name()] || (p != root && strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
		case strings.HasSuffix(p, ".js") && !strings.HasSuffix(p, ".min.js"), strings.HasSuffix(p, ".html"):
			b, rerr := os.ReadFile(p)
			if rerr != nil {
				cannot(p, rerr)
				return nil
			}
			src := strings.Split(string(b), "\n")
			if strings.HasSuffix(p, ".html") {
				src = jssrc.HTMLScripts(src)
			}
			collect(out, jssrc.Tokens(src))
		}
		return nil
	})
	propsCache[root] = props{out, unread}
	return out, unread
}

// collect adds each `{ name: <delay>` or `, name: <delay>` property of toks whose value reads as a number to out.
func collect(out map[string][]float64, toks []jssrc.Token) {
	consts := bindings(toks)
	for i := 1; i+2 < len(toks); i++ {
		if (toks[i].Kind != jssrc.Ident && toks[i].Kind != jssrc.String) || toks[i+1].Text != ":" || (toks[i-1].Text != "{" && toks[i-1].Text != ",") {
			continue
		}
		v, ok := interval(toks[i+2:jssrc.Expr(toks, i+2)], consts)
		if !ok {
			continue
		}
		name, dup := toks[i].Text, false
		for _, x := range out[name] {
			dup = dup || x == v
		}
		if !dup {
			out[name] = append(out[name], v)
		}
	}
}

// member reads a delay written `a.b.name` (or `name`) as the one value of the property name, when there is one.
func member(delay []jssrc.Token, props map[string][]float64) (float64, bool) {
	if len(delay) == 0 || len(delay)%2 == 0 {
		return 0, false
	}
	for k, t := range delay {
		if (k%2 == 0) != (t.Kind == jssrc.Ident) || (k%2 == 1 && t.Text != ".") {
			return 0, false
		}
	}
	if vs := props[delay[len(delay)-1].Text]; len(vs) == 1 {
		return vs[0], true
	}
	return 0, false
}
