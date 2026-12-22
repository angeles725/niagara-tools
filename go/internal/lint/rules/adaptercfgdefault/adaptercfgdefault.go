// Package adaptercfgdefault is lint-adapter-cfg-default (audit 2026-10-03 A7-D1): a pure-model Cfg field whose default
// differs from the default of the @NiagaraProperty slot the Baja adapter fills it from. The station starts with the
// slot default; a pure JUnit test that builds `new Cfg()` runs with the field's default instead, so the two
// configurations the module is tested and deployed with drift apart (types/logic.md § stateful controller: one
// `step(now, inputs, Cfg)`, the BComponent a thin slot adapter). toolbelt/lint-adapter-cfg-default.sh is the wrapper
// and its header is the user-facing contract.
//
// It is a lint.TreeRule over each module root: every *.java under a -rt part's src/ (srcTest/ and a part's own test/
// and build/ not entered), read as javasrc tokens. A Cfg is any class whose simple name ends in "Cfg". The adapter's
// link is an assignment statement `<x>.<field> = get<Slot>();`, optionally `get<Slot>().getMillis()` or `.getSeconds()`
// for a BRelTime slot, where <field> is a field of a Cfg of the same part and <slot> a @NiagaraProperty of the part.
// Fields and slots are keyed by (class, name): the field is the one of the Cfg type <x> is declared with in the link's
// top-level class (or the part's only field of that name when <x> is declared elsewhere), the slot the one declared on
// a class enclosing the link (or the part's only slot of that name, an inherited one); a link these cannot resolve to
// exactly one field and one slot is not judged. The field's default is its literal initializer (a number, optionally
// negative, or true/false) or Java's 0/false when it has none; the slot's is its defaultValue when that is such a
// literal or BRelTime.make/makeSeconds/makeMinutes/makeHours(<n>). Anything else (a computed initializer, a field with
// several declarators, any other right-hand side, a default it cannot evaluate) is not judged.
package adaptercfgdefault

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name n4lint accepts and every row prints in its check column.
const ID = "lint-adapter-cfg-default"

// Spec registers the rule: [--strict] [--] <module-root>... (each root on its own), WARN rows (exit 1 under
// --strict), left out of n4lint --all (a module root).
func Spec() lint.Spec {
	return lint.Spec{Tree: rule{}, ManyRoots: true, ModuleRoot: true, Usage: "usage: lint-adapter-cfg-default.sh [--strict] <module-root>...",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java under a -rt part's src/ (wrong path: pass the module root)"}}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var rtPart = regexp.MustCompile(`^(.*/)?[^/]+-rt/src/`)

// part keys fields and slots by bare name to every declaration of that name: two Cfg classes (or two components)
// of a part may share one, so a link is resolved through its receiver's type and its enclosing class.
type part struct {
	fields map[string][]field
	slots  map[string][]slot
	links  []link
}

// CheckTree reads each -rt part's Cfg fields, slots and adapter assignments, then compares the linked defaults.
func (rule) CheckTree(files []*javasrc.File) ([]lint.Finding, error) {
	var order []string
	parts := map[string]*part{}
	for _, f := range files {
		m := rtPart.FindString(f.Path)
		if m == "" {
			continue
		}
		p := parts[m]
		if p == nil {
			p = &part{fields: map[string][]field{}, slots: map[string][]slot{}}
			parts[m] = p
			order = append(order, m)
		}
		p.read(f)
	}
	if len(order) == 0 {
		return nil, lint.ErrEmptyRoot
	}
	var out []lint.Finding
	for _, k := range order {
		out = append(out, parts[k].drift()...)
	}
	// rows go by file, then line: parts are read in walk order, links in source order
	slices.SortStableFunc(out, func(a, b lint.Finding) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line))
	})
	return out, nil
}

// read adds one file's Cfg fields, slots and adapter assignments to the part.
func (p *part) read(f *javasrc.File) {
	toks := f.Tokens()
	classes := javasrc.Classes(toks)
	quals := qualified(classes)
	for i, c := range classes {
		if c.Kind == "class" && strings.HasSuffix(c.Name, "Cfg") {
			for _, fd := range javasrc.Fields(toks, c.Body) {
				if v, ok := fieldDefault(toks, fd); ok && !fd.Static {
					p.fields[fd.Name] = append(p.fields[fd.Name], field{c.Name, quals[i], f.Path, fd.Line, v})
				}
			}
		}
	}
	base := f.Path[strings.LastIndexByte(f.Path, '/')+1:]
	javasrc.NiagaraProperties(f.Stripped(), func(text string, line int) {
		if s, name, ok := property(text); ok {
			s.owner, s.file, s.line = annotated(classes, quals, line), base, line
			p.slots[name] = append(p.slots[name], s)
		}
	})
	p.links = append(p.links, links(toks, classes, quals)...)
}

// drift is one row per linked field whose default differs from the default of the slot it is filled from.
func (p *part) drift() []lint.Finding {
	var out []lint.Finding
	seen := map[string]bool{}
	for _, l := range p.links {
		fd, okF := p.field(l)
		s, okS := p.slot(l)
		key := fd.qual + "." + l.field + "\x00" + s.owner + "." + l.slot
		if !okF || !okS || seen[key] {
			continue
		}
		seen[key] = true
		want, ok := convert(s, l.conv)
		if !ok || want.isBool != fd.def.isBool || want == fd.def {
			continue
		}
		out = append(out, lint.Finding{Path: fd.path, Line: fd.line + 1, Msg: fd.class + "." + l.field + " defaults to " +
			fd.def.String() + " but slot " + l.slot + " (" + s.file + ":" + strconv.Itoa(s.line) + ") defaults to " + want.String() +
			": a pure test built from new Cfg() runs a configuration the station never starts with -- initialize the field to the slot default"})
	}
	return out
}
