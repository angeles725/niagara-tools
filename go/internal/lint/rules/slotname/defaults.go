package slotname

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// mirrors is the comment line above a @NiagaraProperty that says the property keeps a Tridium slot's default.
var mirrors = regexp.MustCompile(`^//\s*tridium-default:\s*([A-Za-z]\w*:[A-Z]\w*)\.(\w+)\s*$`)

// squash is s with every run of white space one space, so a default wrapped over lines still equals the index's.
func squash(s string) string { return strings.Join(strings.Fields(s), " ") }

// defaults reads the @NiagaraProperty annotations whose line above is `// tridium-default: module:Type.slot`.
func (r rule) defaults(f *javasrc.File) []lint.Finding {
	code := strings.Join(f.Stripped(), "\n")
	var out []lint.Finding
	for _, an := range typeindex.Annotations(code) {
		line := strings.Count(code[:an.Offset], "\n") // 0-based
		if an.Kind != typeindex.Property || line == 0 {
			continue
		}
		m := mirrors.FindStringSubmatch(strings.TrimSpace(f.Raw[line-1]))
		if m == nil {
			continue
		}
		out = append(out, r.mirror(an, m[1], m[2], line+1)...)
	}
	return out
}

// mirror judges one property against the docSource default of the slot it says it mirrors.
func (r rule) mirror(an typeindex.Annotation, spec, slot string, line int) []lint.Finding {
	name := an.Attrs["name"]
	head := `@NiagaraProperty "` + name + `": `
	class, ok := r.x.Class(spec)
	if !ok {
		msg := head + spec + " is not in the " + r.x.Version + " registry"
		return []lint.Finding{{Line: line, Severity: lint.Warn, Msg: msg + guide}}
	}
	s, _, res := r.x.Slot(class, slot)
	switch {
	case res == typeindex.Unknown:
		return nil
	case res == typeindex.Missing || s.Kind != typeindex.Property:
		msg := head + spec + ` has no slot "` + slot + `" to mirror`
		return []lint.Finding{{Line: line, Severity: lint.Warn, Msg: msg + guide}}
	case s.Default == "":
		msg := head + "the index holds no docSource default for " + spec + "." + slot +
			" (build it with type-index.sh --source)"
		return []lint.Finding{{Line: line, Severity: lint.Advisory, Msg: msg + guide}}
	}
	got, has := an.Attrs["defaultValue"]
	if has && squash(got) == squash(s.Default) {
		return nil
	}
	msg := head + `defaultValue "` + got + `" differs from the docSource default "` + s.Default + `" of ` + spec + "." +
		slot + `, which "// tridium-default:" says it mirrors`
	return []lint.Finding{{Line: line, Severity: lint.Warn, Msg: msg + guide}}
}
