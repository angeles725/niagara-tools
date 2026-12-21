package typeindex

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// Sources are the inputs of Build. Home is the install (its modules/*.jar hold the module.xml registries). Bajadoc
// are directories of .bajadoc files; with none, the .bajadoc entries of Home/modules/docDeveloper-doc.jar. Source is
// a docSource tree of Java files (optional: without it no default is indexed).
type Sources struct {
	Home    string
	Bajadoc []string
	Source  string
}

// Stats counts what Build read, for the command's report.
type Stats struct {
	Modules, Types, Classes, Properties, Actions, Topics, Defaults, Keys, Skipped int
}

// Build reads the sources into an index.
func Build(s Sources) (*Index, error) {
	x, _, err := BuildStats(s)
	return x, err
}

// BuildStats is Build and the counts of what it read; Skipped is the number of bajadoc or source files that could not
// be parsed.
func BuildStats(s Sources) (*Index, Stats, error) {
	var st Stats
	x := &Index{Flags: true, Modules: map[string]Module{}, Types: map[string]string{}, Classes: map[string]Class{},
		Lexicon: map[string][]string{}}
	if err := readModules(s.Home, x); err != nil {
		return nil, st, err
	}
	if x.Version = version(x); x.Version == "" {
		return nil, st, fmt.Errorf("no module of %s has a vendorVersion", s.Home)
	}
	bad := func(err error) {
		if err != nil {
			st.Skipped++
		}
	}
	if len(s.Bajadoc) == 0 {
		jar := filepath.Join(s.Home, "modules", "docDeveloper-doc.jar")
		err := eachJarEntry(jar, ".bajadoc", func(_ string, data []byte) { bad(parseBajadoc(data, x)) })
		if err != nil {
			return nil, st, err
		}
	}
	for _, dir := range s.Bajadoc {
		if err := eachFile(dir, ".bajadoc", func(_ string, data []byte) { bad(parseBajadoc(data, x)) }); err != nil {
			return nil, st, err
		}
	}
	if s.Source != "" {
		err := eachFile(s.Source, ".java", func(path string, data []byte) {
			lines, _ := javasrc.Lines(strings.NewReader(string(data)))
			st.Defaults += parseSource(filepath.Base(path), lines, x)
		})
		if err != nil {
			return nil, st, err
		}
	}
	st.Modules, st.Types, st.Classes = len(x.Modules), len(x.Types), len(x.Classes)
	st.Keys = sortKeys(x.Lexicon)
	for _, c := range x.Classes {
		for _, sl := range c.Slots {
			switch sl.Kind {
			case Property:
				st.Properties++
			case Action:
				st.Actions++
			case Topic:
				st.Topics++
			}
		}
	}
	return x, st, nil
}

// eachFile calls fn on every file under dir that ends in ext; a directory that cannot be read is an error (never an
// empty walk).
func eachFile(dir, ext string, fn func(path string, data []byte)) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ext) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fn(path, data)
		return nil
	})
}

// eachJarEntry calls fn on every entry of a zip whose name ends in ext. A jar that is absent is not an error (the
// install has no docDeveloper help part); a jar that is there and cannot be read is.
func eachJarEntry(jar, ext string, fn func(name string, data []byte)) error {
	zr, err := zip.OpenReader(jar)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if !strings.HasSuffix(f.Name, ext) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return err
		}
		fn(f.Name, data)
	}
	return nil
}
