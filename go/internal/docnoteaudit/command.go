// Package docnoteaudit compares guide notes with a local text corpus.
package docnoteaudit

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const usage = "usage: doc-note-audit <guide-dir> <help-dir>"

func Main(args []string, s cli.Stdio) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(s.Out, usage)
		return 0
	}
	if len(args) != 2 || strings.HasPrefix(args[0], "-") || strings.HasPrefix(args[1], "-") {
		fmt.Fprintln(s.Err, usage)
		return 2
	}
	if err := audit(args[0], args[1], s.Out); err != nil {
		fmt.Fprintln(s.Err, "doc-note-audit:", err)
		return 3
	}
	return 0
}

func audit(guides, help string, out io.Writer) error {
	var notes []note
	err := walk(guides, ".md", func(path, text string) {
		notes = append(notes, guideNotes(path, text)...)
	})
	if err != nil {
		return err
	}
	if len(notes) == 0 {
		return fmt.Errorf("%s: no guide notes found", guides)
	}

	// Index only the requested words. Each help file is read once, even when
	// several notes ask for the same symbol. Don't print a partial audit.
	hits := make(map[string][]string)
	for _, n := range notes {
		for _, term := range n.terms {
			hits[term] = nil
		}
	}
	err = walk(help, ".txt", func(path, text string) {
		line := 0
		for row := range strings.Lines(text) {
			line++
			for word := range strings.FieldsFuncSeq(row, separator) {
				refs, wanted := hits[word]
				if !wanted || len(refs) == 3 {
					continue
				}
				ref := fmt.Sprintf("%s:%d", path, line)
				if len(refs) == 0 || refs[len(refs)-1] != ref {
					hits[word] = append(refs, ref)
				}
			}
		}
	})
	if err != nil {
		return err
	}

	for _, n := range notes {
		if len(n.terms) == 0 {
			fmt.Fprintln(out, "UNSEARCHABLE", n.ref)
		}
		for _, term := range n.terms {
			if refs := hits[term]; len(refs) > 0 {
				fmt.Fprintln(out, "REVIEW", n.ref, term, strings.Join(refs, " "))
			} else {
				fmt.Fprintln(out, "NO_HIT", n.ref, term)
			}
		}
	}
	return nil
}

func separator(r rune) bool {
	return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_')
}

func walk(root, ext string, visit func(path, text string)) error {
	found := false
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == root && !entry.IsDir() {
			return fmt.Errorf("%s: expected a directory", path)
		}
		if !entry.Type().IsRegular() || filepath.Ext(path) != ext {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(data)
		if !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
			return fmt.Errorf("%s: expected UTF-8 text without NUL", path)
		}
		if strings.TrimSpace(text) != "" {
			found = true
			visit(filepath.ToSlash(rel), text)
		}
		return nil
	})
	if err == nil && !found {
		return fmt.Errorf("%s: no nonempty %s files", root, ext)
	}
	return err
}
