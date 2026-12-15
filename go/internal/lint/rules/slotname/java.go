package slotname

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

var (
	importRe = regexp.MustCompile(`(?m)^\s*import\s+([\w.]+?)(\.\*)?\s*;`)
	classRe  = regexp.MustCompile(`\bclass\s+(\w+)(?:\s+extends\s+([\w.]+))?`)
	ownProp  = regexp.MustCompile(`\b(Property|Action|Topic)\s+(\w+)\s*=\s*new(?:Property|Action|Topic)\s*\(`)
	notAType = map[string]bool{"return": true, "new": true, "throw": true, "else": true, "case": true, "package": true,
		"import": true, "instanceof": true, "assert": true}
	declAfter = map[string]bool{"=": true, ";": true, ",": true, ")": true, ":": true}
)

// resolver turns a simple class name of the file into a class of the index through the file's imports.
type resolver struct {
	x        *typeindex.Index
	explicit map[string]string
	wild     []string
}

func newResolver(x *typeindex.Index, code string) resolver {
	r := resolver{x: x, explicit: map[string]string{}}
	for _, m := range importRe.FindAllStringSubmatch(code, -1) {
		if m[2] == ".*" {
			r.wild = append(r.wild, m[1])
		} else {
			r.explicit[m[1][strings.LastIndexByte(m[1], '.')+1:]] = m[1]
		}
	}
	return r
}

// class is the indexed class a declared name means, or "" when the index does not know it.
func (r resolver) class(name string) string {
	if strings.Contains(name, ".") {
		if _, ok := r.x.Classes[name]; ok {
			return name
		}
		return ""
	}
	if q, ok := r.explicit[name]; ok {
		if _, ok := r.x.Classes[q]; ok {
			return q
		}
		return ""
	}
	for _, pkg := range r.wild {
		if _, ok := r.x.Classes[pkg+"."+name]; ok {
			return pkg + "." + name
		}
	}
	return ""
}

// declared maps each variable the file declares once, with one type, to that type's name as written.
func declared(toks []javasrc.Token) map[string]string {
	out, bad := map[string]string{}, map[string]bool{}
	for i := 0; i+2 < len(toks); i++ {
		t, n, after := toks[i], toks[i+1], toks[i+2]
		idents := t.Kind == javasrc.TokIdent && n.Kind == javasrc.TokIdent
		if !idents || notAType[t.Text] || notAType[n.Text] || !declAfter[after.Text] {
			continue
		}
		name := t.Text
		for j := i - 1; j >= 1 && toks[j].Text == "." && toks[j-1].Kind == javasrc.TokIdent; j -= 2 {
			name = toks[j-1].Text + "." + name
		}
		if old, seen := out[n.Text]; seen && old != name {
			bad[n.Text] = true
		}
		out[n.Text] = name
	}
	for n := range bad {
		delete(out, n)
	}
	return out
}

// ownClass is the file's one class that extends an indexed class, with the slots its own annotations declare; ok is
// false for a file with no such single class.
func (r rule) ownClass(code string, res resolver) (target, bool) {
	ms := classRe.FindAllStringSubmatch(code, -1)
	if len(ms) != 1 || ms[0][2] == "" {
		return target{}, false
	}
	class := res.class(ms[0][2])
	if class == "" {
		return target{}, false
	}
	own := map[string]string{}
	for _, an := range typeindex.Annotations(code) {
		if n := an.Attrs["name"]; n != "" {
			own[n] = an.Kind
		}
	}
	for _, m := range ownProp.FindAllStringSubmatch(code, -1) {
		own[m[2]] = strings.ToLower(m[1])
	}
	return target{label: ms[0][1], class: class, own: own}, true
}

// java reads the lookups of a Java file as tokens (a comment or a string never matches).
func (r rule) java(f *javasrc.File) []lint.Finding {
	toks := javasrc.Tokens(f.Stripped())
	code := strings.Join(f.Stripped(), "\n")
	res := newResolver(r.x, code)
	vars := declared(toks)
	self, hasSelf := r.ownClass(code, res)
	added := adds(toks)
	var out []lint.Finding
	for k := 0; k+3 < len(toks); k++ {
		m := toks[k]
		if _, known := expects[m.Text]; !known || m.Kind != javasrc.TokIdent || toks[k+1].Text != "(" ||
			toks[k+2].Kind != javasrc.TokLiteral || !strings.HasPrefix(toks[k+2].Text, `"`) {
			continue
		}
		t, ok := r.receiver(toks, k, vars, res, self, hasSelf)
		if !ok {
			continue
		}
		t.dynamic = added
		slot := strings.Trim(toks[k+2].Text, `"`)
		if fd, bad := r.judge(t, m.Text, slot, m.Line+1); bad && !linescan.WaivedAbove(f, m.Line, marker, false) {
			out = append(out, fd)
		}
	}
	return out
}

// receiver is the target of the call whose method name is toks[k]: a declared variable, this, or no receiver in the
// file's own class.
func (r rule) receiver(toks []javasrc.Token, k int, vars map[string]string, res resolver, self target,
	hasSelf bool) (target, bool) {
	if k == 0 {
		return target{}, false
	}
	prev := toks[k-1]
	if prev.Text != "." {
		if prev.Kind == javasrc.TokIdent || !hasSelf { // a declaration of a method named get, or no own class to read
			return target{}, false
		}
		return self, true
	}
	if k < 2 || toks[k-2].Kind != javasrc.TokIdent || k >= 3 && toks[k-3].Text == "." {
		return target{}, false
	}
	if toks[k-2].Text == "this" {
		return self, hasSelf
	}
	name, ok := vars[toks[k-2].Text]
	if !ok {
		return target{}, false
	}
	class := res.class(name)
	if class == "" {
		return target{}, false
	}
	return target{label: name[strings.LastIndexByte(name, '.')+1:], class: class}, true
}

// adds are the names the file passes to a call add("name", ...) or addProperty("name", ...): slots it creates at run
// time.
func adds(toks []javasrc.Token) map[string]bool {
	out := map[string]bool{}
	for k := 0; k+3 < len(toks); k++ {
		if (toks[k].Text == "add" || toks[k].Text == "addProperty") && toks[k+1].Text == "(" &&
			toks[k+2].Kind == javasrc.TokLiteral && strings.HasPrefix(toks[k+2].Text, `"`) {
			out[strings.Trim(toks[k+2].Text, `"`)] = true
		}
	}
	return out
}
