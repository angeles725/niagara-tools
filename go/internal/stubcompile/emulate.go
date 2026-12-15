package stubcompile

import (
	"regexp"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// Slotomatic emulation. A template or fixture is written before `:slotomatic` ran: the AUTO region holding the slot
// constants, the typed accessors, the action invokers and TYPE is absent, and without it every use of `getFoo()`
// fails to compile. Emulate adds, to a COPY of the source that javac reads (never to the kit file), the members
// slotomatic writes for each annotation, with bodies that throw like the stubs. Real slotomatic output looked at for
// the shapes: `public static final Property p = newProperty(..)`, `public double getP() { return getDouble(p); }`,
// `public void setP(double v)`, `public static final Action a = newAction(..)`, `public BR a(BP parameter)`,
// `public static final Type TYPE = Sys.loadType(..)` and `public Type getType()`.
// The limits are in build-verify.md § Compile against stubs: only `class` declarations, only these annotations.

var (
	slotRE  = regexp.MustCompile(`@Niagara(Property|Action|Topic)\s*\(`)
	typedRE = regexp.MustCompile(`@NiagaraType\b`)
	declRE  = regexp.MustCompile(`(?:^|[^.\w])(class|interface|enum|record)\s+\w+`)
	keyRE   = regexp.MustCompile(`^(\w+)\s*=\s*"`)
)

// slot is one @NiagaraProperty, @NiagaraAction or @NiagaraTopic of a class: its kind and its string arguments.
type slot struct {
	kind string
	args map[string]string
}

// target is the class the annotations before it belong to.
type target struct {
	typed bool
	slots []slot
}

// Emulate returns src with the slotomatic members added before the closing brace of each annotated class, on the
// line of that brace (so line numbers of the original hold), or src itself when nothing is to be added. Comments
// are dropped from the result: it is for javac, not for a reader.
func Emulate(src string) string {
	code, _ := javasrc.Strip(strings.Split(src, "\n"))
	masked := javasrc.MaskLiterals(code)
	c, m := strings.Join(code, "\n"), strings.Join(masked, "\n")
	targets := map[int]*target{} // by offset of the class keyword
	at := func(from int) *target {
		d := declRE.FindStringSubmatchIndex(m[from:])
		if d == nil || m[from+d[2]:from+d[3]] != "class" {
			return nil
		}
		kw := from + d[2]
		if targets[kw] == nil {
			targets[kw] = &target{}
		}
		return targets[kw]
	}
	for _, loc := range typedRE.FindAllStringIndex(m, -1) {
		if t := at(loc[1]); t != nil {
			t.typed = true
		}
	}
	for _, loc := range slotRE.FindAllStringSubmatchIndex(m, -1) {
		open := loc[1] - 1
		end := matching(m, open)
		if end < 0 {
			continue
		}
		if t := at(end); t != nil {
			t.slots = append(t.slots, slot{m[loc[2]:loc[3]], stringArgs(c[open+1:end], m[open+1:end])})
		}
	}
	type insert struct {
		at   int
		text string
	}
	var ins []insert
	for kw, t := range targets {
		open := strings.IndexByte(m[kw:], '{')
		if open < 0 {
			continue
		}
		open += kw
		if end := matching(m, open); end > 0 {
			if text := members(t, m[open+1:end]); text != "" {
				ins = append(ins, insert{end, text})
			}
		}
	}
	sort.Slice(ins, func(i, j int) bool { return ins[i].at > ins[j].at })
	if len(ins) == 0 {
		return src
	}
	for _, in := range ins {
		c = c[:in.at] + in.text + c[in.at:]
	}
	return c
}

// matching is the index of the bracket that closes the one at s[open] (parentheses and braces nest alike in the
// masked text, where no literal holds one), or -1.
func matching(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '(', '{':
			depth++
		case ')', '}':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}

// stringArgs reads the top-level `key = "value"` arguments of an annotation (code is its text, masked the same text
// with literals blanked): a nested `@Facet(name = "..")` is not an argument of the annotation itself.
func stringArgs(code, masked string) map[string]string {
	out := map[string]string{}
	depth := 0
	for i := 0; i < len(masked); i++ {
		switch masked[i] {
		case '(', '{':
			depth++
		case ')', '}':
			depth--
		default:
			if k := keyRE.FindStringSubmatchIndex(masked[i:]); depth == 0 && k != nil && (i == 0 || !identByte(masked[i-1])) {
				q := i + k[1]
				if e := strings.IndexByte(masked[q:], '"'); e >= 0 {
					out[masked[i+k[2]:i+k[3]]] = code[q : q+e]
					i = q + e
				}
			}
		}
	}
	return out
}

func identByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b|0x20 >= 'a' && b|0x20 <= 'z'
}
