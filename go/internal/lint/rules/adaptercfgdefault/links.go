package adaptercfgdefault

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// field is one Cfg field with a judged default; qual is its class's dotted name with every enclosing class
// (PanControl.Cfg), class the simple name the row prints.
type field struct {
	class, qual, path string
	line              int // 0-based
	def               value
}

// slot is one @NiagaraProperty with an evaluated default; rel marks a BRelTime default (num in milliseconds). owner
// is the dotted name of the class the annotation is declared on.
type slot struct {
	owner, file string
	line        int // 1-based
	def         value
	rel         bool
}

// link is one `<x>.<field> = get<Slot>()[.getMillis()|.getSeconds()];`. recv is the dotted Cfg type <x> is
// declared with in the link's top-level class ("" when no Cfg-typed declaration of <x> is there, ambiguous when
// several types are); chain the dotted names of the classes enclosing the statement, innermost first.
type link struct {
	field, slot, conv, recv string
	chain                   []string
}

// ambiguous marks a receiver declared with several Cfg types: such a link is not judged.
const ambiguous = "\x00ambiguous"

// field resolves a link's Cfg field: the field of that name in the class the receiver is declared with, or, when
// the receiver's declaration is not in the link's class, the part's only field of that name. Two candidates the
// receiver cannot tell apart are not judged (no row rather than a row against the wrong class).
func (p *part) field(l link) (field, bool) {
	cands := p.fields[l.field]
	if l.recv == ambiguous {
		return field{}, false
	}
	if l.recv != "" {
		var hit []field
		for _, f := range cands {
			// the type as written may be shorter (Cfg inside PanControl) or package-qualified (com.a.PanCfg)
			if f.qual == l.recv || strings.HasSuffix(f.qual, "."+l.recv) || strings.HasSuffix(l.recv, "."+f.qual) {
				hit = append(hit, f)
			}
		}
		cands = hit
	}
	if len(cands) != 1 {
		return field{}, false
	}
	return cands[0], true
}

// slot resolves a link's slot: the slot of that name declared on a class enclosing the link (innermost first), or,
// when none is (an inherited slot), the part's only slot of that name; several are not judged.
func (p *part) slot(l link) (slot, bool) {
	cands := p.slots[l.slot]
	for _, c := range l.chain {
		for _, s := range cands {
			if s.owner == c {
				return s, true
			}
		}
	}
	if len(cands) != 1 {
		return slot{}, false
	}
	return cands[0], true
}

// qualified is each class's dotted name with its enclosing classes (Outer.Inner), in Classes order.
func qualified(classes []javasrc.Class) []string {
	out := make([]string, len(classes))
	for i, c := range classes {
		out[i] = c.Name
		for j := i - 1; j >= 0; j-- { // the innermost enclosing class is the nearest earlier one whose body holds c
			if o := classes[j]; o.Body[0] <= c.At && c.At < o.Body[1] {
				out[i] = out[j] + "." + c.Name
				break
			}
		}
	}
	return out
}

// enclosing is the dotted names of the classes whose body holds token k, innermost first.
func enclosing(classes []javasrc.Class, quals []string, k int) []string {
	var out []string
	for i := len(classes) - 1; i >= 0; i-- {
		if c := classes[i]; c.Body[0] <= k && k < c.Body[1] {
			out = append(out, quals[i])
		}
	}
	return out
}

// annotated is the class an annotation at 1-based line belongs to: the first class declared on or after it.
func annotated(classes []javasrc.Class, quals []string, line int) string {
	for i, c := range classes {
		if c.Line+1 >= line {
			return quals[i]
		}
	}
	return ""
}

// receiverType is the dotted Cfg type <x> is declared with (`T x` followed by =, ;, , or ) -- a field, a local or
// a parameter) inside the top-level class of the link: "" with no such declaration, ambiguous with several types.
func receiverType(toks []javasrc.Token, body [2]int, x string) string {
	found := ""
	for j := body[0] + 1; j+1 < body[1]; j++ {
		if toks[j].Text != x || toks[j-1].Kind != javasrc.TokIdent || !strings.HasSuffix(toks[j-1].Text, "Cfg") {
			continue
		}
		switch toks[j+1].Text {
		case "=", ";", ",", ")":
		default:
			continue
		}
		if toks[j+1].Text == "=" && j+2 < body[1] && toks[j+2].Text == "=" {
			continue // x == ...
		}
		typ, i := toks[j-1].Text, j-1
		for i >= 2 && toks[i-1].Text == "." && toks[i-2].Kind == javasrc.TokIdent {
			typ, i = toks[i-2].Text+"."+typ, i-2
		}
		if found != "" && found != typ {
			return ambiguous
		}
		found = typ
	}
	return found
}

// links finds every `<x>.<field> = get<Slot>()[.getMillis()|.getSeconds()];` statement, with its receiver's
// declared Cfg type and its enclosing classes.
func links(toks []javasrc.Token, classes []javasrc.Class, quals []string) []link {
	var out []link
	for k := 0; k+7 < len(toks); k++ {
		if toks[k].Kind != javasrc.TokIdent || toks[k+1].Text != "." || toks[k+2].Kind != javasrc.TokIdent || toks[k+3].Text != "=" ||
			toks[k+4].Text == "=" || k > 0 && toks[k-1].Text == "." {
			continue
		}
		g := toks[k+4].Text
		if !strings.HasPrefix(g, "get") || len(g) < 4 || toks[k+5].Text != "(" || toks[k+6].Text != ")" {
			continue
		}
		j, conv := k+7, ""
		if j+3 < len(toks) && toks[j].Text == "." && (toks[j+1].Text == "getMillis" || toks[j+1].Text == "getSeconds") &&
			toks[j+2].Text == "(" && toks[j+3].Text == ")" {
			conv, j = toks[j+1].Text, j+4
		}
		if j >= len(toks) || toks[j].Text != ";" {
			continue
		}
		l := link{field: toks[k+2].Text, slot: strings.ToLower(g[3:4]) + g[4:], conv: conv, chain: enclosing(classes, quals, k)}
		for i := range classes { // the outermost class holding the statement bounds the receiver's declaration
			if c := classes[i]; c.Body[0] <= k && k < c.Body[1] {
				l.recv = receiverType(toks, c.Body, toks[k].Text)
				break
			}
		}
		out = append(out, l)
	}
	return out
}
