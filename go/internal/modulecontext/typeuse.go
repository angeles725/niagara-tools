package modulecontext

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/jssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/indexed"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

var moduleFiles = lint.Selection{
	Names:      []string{"*.java", "*.js", "module-include.xml"},
	Except:     []string{"*.min.js"},
	Prune:      []string{"srcTest", "node_modules", "build", "vendor", "dist"},
	PrunePaths: lint.PartOutputs(),
}

// The spec shapes and type contexts of lint-type-spec, which does not export them.
var (
	bName         = regexp.MustCompile(`^B[A-Z][A-Za-z0-9_]*$`)
	specRe        = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_]*):([A-Z][A-Za-z0-9_]*)$`)
	fromRe        = regexp.MustCompile(`(?i)\bfrom\s+([A-Za-z][A-Za-z0-9_]*):([A-Z][A-Za-z0-9_]*)`)
	javaContext   = set("getType loadType getTypeInfo AgentOn BTypeSpec TypeSpec types getAgents")
	scriptContext = set("$ getType hasType isType")
)

func set(names string) map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields(names) {
		m[n] = true
	}
	return m
}

// use is how often the module names a framework type; class is "" when the index does not have it.
type use struct {
	class string
	n     int
}

type scan struct {
	x     *typeindex.Index
	specs map[string]string // class -> module:Type
	own   indexed.Own
	mine  map[string]bool // the module's own classes, qualified and simple
	uses  map[string]*use
}

// readOwn is what the module declares; a module-include.xml that cannot be read is an error, not a module without one.
func readOwn(root string) (indexed.Own, error) {
	own := indexed.ReadOwn(root)
	if len(own.Unread) > 0 {
		return own, fmt.Errorf("cannot read %s", own.Unread[0])
	}
	return own, nil
}

// typeUses reads the module's sources and counts every framework type they name.
func typeUses(root string, x *typeindex.Index) (map[string]*use, error) {
	own, err := readOwn(root)
	if err != nil {
		return nil, err
	}
	s := &scan{x: x, specs: map[string]string{}, own: own, mine: map[string]bool{},
		uses: map[string]*use{}}
	for spec, class := range x.Types {
		if have, ok := s.specs[class]; !ok || spec < have {
			s.specs[class] = spec
		}
	}
	var sources []*javasrc.File
	_, err = indexed.Scan(root, moduleFiles, func(f *javasrc.File) ([]lint.Finding, error) {
		sources = append(sources, f)
		if filepath.Ext(f.Path) == ".java" {
			s.declare(f)
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	for _, f := range sources {
		switch filepath.Ext(f.Path) {
		case ".java":
			s.java(f)
		case ".js":
			s.script(f)
		default:
			if err := s.include(f.Path); err != nil {
				return nil, err
			}
		}
	}
	return s.uses, nil
}

func (s *scan) script(f *javasrc.File) {
	toks := jssrc.Tokens(f.Raw)
	for k, t := range toks {
		if t.Kind != jssrc.String {
			continue
		}
		called := false
		for j := k - 1; j >= 0 && j >= k-6 && toks[j].Text != ";"; j-- {
			called = called || scriptContext[toks[j].Text]
		}
		s.literal(t.Text, called)
	}
}

// include counts the <on type> of a module-include.xml.
func (s *scan) include(path string) error {
	sc, err := indexed.Open(path)
	if err != nil {
		return err
	}
	for i, e := range sc.Doc.Elements() {
		if v, ok := e.Attr("type"); ok && e.Name == "on" {
			if module, typ, ok := sc.Spec(i, v, true); ok {
				s.literal(module+":"+typ, true)
			}
		}
	}
	return nil
}

// literal counts the type specs of one string: the whole of it, or the types of its BQL from clauses.
func (s *scan) literal(text string, called bool) {
	found := specRe.FindAllStringSubmatch(text, 1)
	if found == nil {
		found, called = fromRe.FindAllStringSubmatch(text, -1), true
	}
	for _, m := range found {
		module, spec := m[1], m[1]+":"+m[2]
		if s.own.Types[module] != nil {
			continue
		}
		if class, ok := s.x.Class(spec); ok {
			s.add(spec, class)
		} else if called || s.x.HasModule(module) { // "Mode:Auto" is no type
			s.add("", spec)
		}
	}
}

// add counts one use: of spec when the index has the class, else of name as not found.
func (s *scan) add(spec, name string) {
	key, class := spec, name
	if spec == "" {
		key, class = name, ""
	}
	if s.uses[key] == nil {
		s.uses[key] = &use{class: class}
	}
	s.uses[key].n++
}
