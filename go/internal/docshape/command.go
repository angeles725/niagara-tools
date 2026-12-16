// Package docshape checks a single help tree without running Gradle or following links.
package docshape

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

const usage = "usage: doc-html-shape <doc-dir>"

func Main(args []string, s cli.Stdio) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(s.Out, usage)
		return 0
	}
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		fmt.Fprintln(s.Err, usage)
		return 2
	}
	root, err := os.OpenRoot(args[0])
	if err != nil {
		fmt.Fprintln(s.Err, "doc-html-shape:", err)
		return 3
	}
	defer root.Close()
	var findings bytes.Buffer
	if err := audit(root.FS(), &findings); err != nil {
		fmt.Fprintln(s.Err, "doc-html-shape:", err)
		return 3
	}
	if findings.Len() == 0 {
		return 0
	}
	if _, err := findings.WriteTo(s.Out); err != nil {
		fmt.Fprintln(s.Err, "doc-html-shape: cannot write findings")
		return 3
	}
	return 1
}

func audit(tree fs.FS, out io.Writer) error {
	// Resolve references by membership only. Never open a path supplied by a TOC entry.
	files := make(map[string]bool)
	var pages []string
	err := fs.WalkDir(tree, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("not a regular file: %s", name)
		}
		files[name] = true
		switch strings.ToLower(path.Ext(name)) {
		case ".html", ".htm":
			pages = append(pages, name)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if !files["toc.xml"] || len(pages) == 0 {
		return errors.New("expected toc.xml and at least one HTML page")
	}
	data, err := read(tree, "toc.xml")
	if err != nil {
		return err
	}
	doc, err := xmlsrc.Parse("toc.xml", data)
	if err != nil || len(doc.Warnings()) != 0 || len(doc.Elements()) == 0 || doc.Elements()[0].Name != "toc" {
		return errors.New("invalid toc.xml")
	}
	for _, elem := range doc.Elements() {
		if target, ok := elem.Attr("target"); ok && elem.Name == "tocitem" {
			checkTarget(target, elem.Line, files, out)
		}
	}
	for _, name := range pages {
		data, err := read(tree, name)
		if err != nil {
			return err
		}
		checkPage(name, data, out)
	}
	return nil
}

func read(tree fs.FS, name string) ([]byte, error) {
	f, err := tree.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	const limit = 4 << 20
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if len(data) > limit {
		return nil, fmt.Errorf("%s exceeds 4 MiB", name)
	}
	return data, err
}

func checkTarget(raw string, line int, files map[string]bool, out io.Writer) {
	u, err := url.Parse(raw)
	if err == nil && (u.IsAbs() || u.Host != "") {
		fmt.Fprintf(out, "WARN  toc.xml:%d: external target not checked\n", line)
		return
	}
	if err != nil || !fs.ValidPath(path.Clean(u.Path)) || strings.Contains(u.Path, `\`) ||
		u.Path == "" || strings.HasSuffix(u.Path, "/") {
		fmt.Fprintf(out, "FAIL  toc.xml:%d: invalid local target %q\n", line, raw)
	} else if !files[path.Clean(u.Path)] {
		fmt.Fprintf(out, "FAIL  toc.xml:%d: missing target %q\n", line, raw)
	}
}
