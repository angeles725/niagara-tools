package typespec

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/jssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/indexed"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

const lexGuide = " (types/module-wiring.md § 4.9)"

// ownLexicons reads the key names of the module's own lexicon files by module name: a module.lexicon (the module is its
// directory's name without the part suffix) or a <module>.lexicon, under root (three levels deep, no build/,
// node_modules or dot directory) and directly in the directories above it and in the sibling parts of a part
// directory, as indexed.ReadOwn finds module-include.xml. A module with no file read has no entry; a file that
// could not be read is recorded in own.
func ownLexicons(root string, own *indexed.Own) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	abs, err := filepath.Abs(root)
	if err != nil {
		return out
	}
	add := func(path string) {
		data, err := os.ReadFile(path)
		if err != nil {
			own.Cannot(path, err)
			return
		}
		name := strings.TrimSuffix(filepath.Base(path), ".lexicon")
		if name == "module" {
			name = part.ReplaceAllString(filepath.Base(filepath.Dir(path)), "$1")
		}
		if out[name] == nil {
			out[name] = map[string]bool{}
		}
		for _, k := range typeindex.LexiconKeys(data) {
			out[name][k] = true
		}
	}
	_ = filepath.WalkDir(abs, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case d.IsDir() && p != abs && (skipDir[d.Name()] || strings.HasPrefix(d.Name(), ".") || depth(abs, p) > 3):
			return filepath.SkipDir
		case !d.IsDir() && strings.HasSuffix(d.Name(), ".lexicon"):
			add(p)
		}
		return nil
	})
	dir := abs
	for i := 0; i < 4 && dir != filepath.Dir(dir); i++ {
		add(filepath.Join(dir, "module.lexicon"))
		if m := part.FindStringSubmatch(filepath.Base(dir)); m != nil {
			// the parts, not their lexicons: Glob would drop one inside a folder that cannot be read
			sibs, _ := filepath.Glob(filepath.Join(filepath.Dir(dir), m[1]+"-*"))
			for _, s := range sibs {
				add(filepath.Join(s, "module.lexicon"))
			}
		}
		dir = filepath.Dir(dir)
	}
	return out
}

var (
	part    = regexp.MustCompile(`^(.+)-(rt|ux|wb|se|doc)$`)
	skipDir = map[string]bool{"build": true, "node_modules": true}
)

func depth(root, p string) int {
	return strings.Count(strings.TrimPrefix(p, root), string(filepath.Separator))
}

// lexJava reads the lexicon keys of a Java file; a `// type-spec-ok: <reason>` line above waives a row.
func (r rule) lexJava(f *javasrc.File) []lint.Finding {
	return r.lexRows(javaRefs(f.Stripped()), func(line int) bool { return linescan.WaivedAbove(f, line-1, marker, false) })
}

// lexScript reads the %lexicon()% calls of the string literals of a script file.
func (r rule) lexScript(f *javasrc.File) []lint.Finding {
	var refs []lexRef
	for _, t := range jssrc.Tokens(f.Raw) {
		if t.Kind == jssrc.String {
			refs = append(refs, pctRefs(t.Text, t.Line+1)...)
		}
	}
	return r.lexRows(refs, func(line int) bool { return linescan.WaivedAbove(f, line-1, marker, false) })
}

// lexXML reads the %lexicon()% calls of the attribute values of a .bog, .px or palette.
func (r rule) lexXML(doc *xmlsrc.Doc) []lint.Finding {
	var refs []lexRef
	for _, e := range doc.Elements() {
		for _, a := range e.Attrs {
			refs = append(refs, pctRefs(a.Value, e.Line)...)
		}
	}
	return r.lexRows(refs, func(int) bool { return false })
}

// lexRows judges each key. An index with no lexicon (built before they were recorded) cannot judge any: one SKIP row
// says how to rebuild it, a module's own keys excepted.
func (r rule) lexRows(refs []lexRef, waived func(int) bool) (out []lint.Finding) {
	for _, ref := range refs {
		fd, bad := r.lexKey(ref)
		if bad && !waived(ref.line) {
			out = append(out, fd)
		}
	}
	return out
}

// lexKey is the finding for one key, or false when it is present or not judged.
func (r rule) lexKey(ref lexRef) (lint.Finding, bool) {
	own, spec := r.lex[ref.module], ref.module+":"+ref.key
	fd := lint.Finding{Line: ref.line, Severity: lint.Warn}
	switch {
	case own[ref.key] || r.x.HasKey(ref.module, ref.key):
		return fd, false
	case own != nil:
		fd.Msg = spec + " is not a key of this module's lexicon"
	case r.own.Types[ref.module] != nil:
		return fd, false // an own module whose lexicon was not found: nothing to compare with
	case !r.x.HasLexicons():
		if r.st.skipped {
			return fd, false
		}
		r.st.skipped = true
		fd.Severity, fd.Status = lint.Info, "SKIP"
		fd.Msg = "lexicon keys not checked: the " + r.x.Version + " index has no lexicon; rebuild it with " +
			"toolbelt/type-index.sh --niagara-home <install>" + lexGuide
		return fd, true
	case !r.x.HasModule(ref.module):
		fd.Msg = spec + ": module " + ref.module + " is not in the " + r.x.Version +
			" registry (not installed, or a misspelled module name)"
	default:
		if !ref.soft {
			fd.Severity = lint.Fail
		}
		fd.Msg = spec + " is not a lexicon key of module " + ref.module + " in the " + r.x.Version + " registry"
		if near := indexed.Nearest(ref.key, r.x.Lexicon[ref.module]); len(near) > 0 {
			fd.Msg += "; did you mean " + ref.module + ":" + strings.Join(near, ", "+ref.module+":") + "?"
		}
	}
	fd.Msg += lexGuide
	return fd, true
}
