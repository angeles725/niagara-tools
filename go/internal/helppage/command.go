// Package helppage checks palette entry names against one explicitly supplied help directory.
package helppage

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

const usage = "usage: help-page-missing <module> <module.palette> <doc-dir>"

var name = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func Main(args []string, s cli.Stdio) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(s.Out, usage)
		return 0
	}
	if len(args) != 3 || !name.MatchString(args[0]) {
		fmt.Fprintln(s.Err, usage)
		return 2
	}
	var report bytes.Buffer
	code, err := check(args[0], args[1], args[2], &report)
	if err == nil {
		_, err = report.WriteTo(s.Out)
	}
	if err != nil {
		fmt.Fprintln(s.Err, "help-page-missing:", err)
		return 3
	}
	return code
}

func check(module, palette, dir string, out io.Writer) (int, error) {
	doc, err := readPalette(palette)
	if err != nil {
		return 3, err
	}
	types, foreign, err := entries(doc, module)
	if err != nil {
		return 3, err
	}
	if len(types) == 0 {
		return 3, fmt.Errorf("no palette entries for %s", module)
	}
	// Compare directory entries, never open a path constructed from XML.
	files, err := os.ReadDir(dir)
	if err != nil {
		return 3, errors.New("cannot read doc directory")
	}
	pages := make(map[string]os.DirEntry)
	for _, f := range files {
		pages[f.Name()] = f
	}
	code := 0
	for _, entry := range types {
		filename := module + "-" + entry.typ + ".html"
		if f := pages[filename]; f != nil {
			info, err := f.Info()
			if err != nil || !info.Mode().IsRegular() {
				return 3, fmt.Errorf("expected a regular file: %s", filename)
			}
			continue
		}
		fmt.Fprintf(out, "WARN  help-page-missing  module.palette:%d  %s absent from supplied directory\n", entry.line, filename)
		code = 1
	}
	fmt.Fprintf(out, "INFO  %s: distinct types checked: %d; foreign types not checked: %d\n", module, len(types), foreign)
	return code, nil
}

func readPalette(path string) (*xmlsrc.Doc, error) {
	const limit = 4 << 20
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("expected a regular palette of at most 4 MiB")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, errors.New("cannot open palette")
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit {
		return nil, errors.New("cannot read palette within 4 MiB")
	}
	doc, err := xmlsrc.Parse("module.palette", data)
	if err != nil || len(doc.Warnings()) != 0 || len(doc.Elements()) == 0 || doc.Elements()[0].Name != "bajaObjectGraph" {
		return nil, errors.New("invalid palette XML")
	}
	return doc, nil
}

type entry struct {
	typ  string
	line int
}

// Only a direct child of the graph or of a palette folder is an entry.
// A component's nested properties are not additional palette offerings.
func entries(doc *xmlsrc.Doc, module string) ([]entry, int, error) {
	aliases := make(map[string]string)
	containers := map[int]bool{0: true}
	seen := make(map[string]bool)
	var local []entry
	foreign := 0
	for i, e := range doc.Elements() {
		if raw, ok := e.Attr("m"); ok {
			sym, mod, _ := strings.Cut(raw, "=")
			if !name.MatchString(sym) || !name.MatchString(mod) || (aliases[sym] != "" && aliases[sym] != mod) {
				return nil, 0, fmt.Errorf("invalid palette mapping at line %d", e.Line)
			}
			aliases[sym] = mod
		}
		if e.Name != "p" || !containers[e.Parent] {
			continue
		}
		raw, _ := e.Attr("t")
		sym, typ, _ := strings.Cut(raw, ":")
		mod := aliases[sym]
		if mod == "" || !name.MatchString(typ) {
			return nil, 0, fmt.Errorf("unresolved palette type at line %d", e.Line)
		}
		if mod == "baja" && (typ == "Folder" || typ == "UnrestrictedFolder") {
			containers[i] = true
			continue
		}
		key := mod + ":" + typ
		if seen[key] {
			continue
		}
		seen[key] = true
		if mod == module {
			local = append(local, entry{typ, e.Line})
		} else {
			foreign++
		}
	}
	return local, foreign, nil
}
