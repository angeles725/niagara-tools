// The token scans of lint-bajascript-calls: which calls are BajaScript calls and which of their forms is wrong (the rule
// itself is in bajascriptcalls.go).

package bajascriptcalls

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/jssrc"
)

const tail = ` (or put "// bajascript-ok: <reason>" on the line above; types/frontend-standard.md § BajaScript call forms)`

var marker = regexp.MustCompile(`bajascript-ok:[ \t]+\S`)

// waived: the line above the 0-based line is a // comment line with a marker and a reason.
func waived(raw []string, line int) bool {
	if line < 1 || line > len(raw) {
		return false
	}
	above := strings.TrimSpace(raw[line-1])
	return strings.HasPrefix(above, "//") && marker.MatchString(above)
}

// bajaCalls are the methods whose object literal argument takes the ok: and fail: callbacks.
var bajaCalls = map[string]bool{"set": true, "invoke": true, "get": true, "resolve": true, "loadSlots": true, "subscribe": true,
	"unsubscribe": true, "unsubscribeAll": true, "serverSideCall": true}

type row struct {
	at  int // the token the row is at: the name of the call
	msg string
}

type scan struct {
	toks  []jssrc.Token
	match []int
	binds []jssrc.Binding
}

// isBaja: the file names baja, as a name that is not a property or as a module id.
func isBaja(toks []jssrc.Token) bool {
	for i, t := range toks {
		switch {
		case t.Kind == jssrc.Ident && t.Text == "baja" && (i == 0 || toks[i-1].Text != "."):
			return true
		case t.Kind == jssrc.String && (strings.HasPrefix(t.Text, "baja!") || strings.HasPrefix(t.Text, "baja/") || strings.HasPrefix(t.Text, "bajaScript")):
			return true
		}
	}
	return false
}

func (s *scan) is(i int, text string) bool {
	return i >= 0 && i < len(s.toks) && s.toks[i].Text == text && s.toks[i].Kind != jssrc.String
}

// rows lists every row of the file in token order.
func (s *scan) rows() []row {
	var out []row
	for i, t := range s.toks {
		if t.Kind != jssrc.Ident || !s.is(i+1, "(") || !s.is(i-1, ".") {
			continue
		}
		lp := i + 1
		args := s.args(lp)
		switch {
		case t.Text == "lex" && s.is(i-2, "baja"):
			out = append(out, row{i, "baja.lex( is deprecated: use the lex module (module:nmodule/js/rc/lex/lex)"})
		case t.Text == "getValueOf":
			out = append(out, row{i, "getValueOf( is deprecated (4.15): use encodeToString() or a typed getter"})
		}
		if t.Text == "set" && len(args) == 1 && !s.is(args[0][0], "{") && s.bajaReceiver(i) {
			out = append(out, row{i, "set( with one argument that is not an object literal on " + s.toks[i-2].Text + ": baja Complex.set takes one " +
				`object literal {slot, value} with a baja value; a bare value leaves slot and value undefined ("Cannot read properties of ` +
				`undefined (reading 'getName')"), which is the call form, not the platform version`})
		}
		for _, a := range args {
			if !s.is(a[0], "{") {
				continue
			}
			if kind := s.literalValue(a); kind != "" && (t.Text == "set" || t.Text == "invoke") {
				out = append(out, row{i, t.Text + "( with a slot and a " + kind + " literal as its value: the value must be a baja value, a JavaScript " +
					kind + ` is rejected ("Can only set BValue Types as Component Properties"); use baja.Double.make(v), baja.String.make(v) and the like`})
			}
			if bajaCalls[t.Text] && s.hasKey(a, "ok", "fail") {
				out = append(out, row{i, t.Text + "( with an ok: or fail: callback: both are deprecated, use the Promise the call returns (.then / .catch)"})
			}
		}
	}
	return out
}

// args are the token ranges of the top-level arguments of the call whose ( is at lp.
func (s *scan) args(lp int) [][2]int {
	var out [][2]int
	from, depth := lp+1, 0
	for j := lp + 1; j <= s.match[lp] && j < len(s.toks); j++ {
		t := s.toks[j]
		if t.Kind == jssrc.Punct {
			switch t.Text {
			case "(", "[", "{":
				depth++
			case ")", "]", "}":
				depth--
			}
		}
		if t.Kind == jssrc.Punct && (depth < 0 || depth == 0 && t.Text == ",") {
			if j > from {
				out = append(out, [2]int{from, j})
			}
			from = j + 1
		}
	}
	return out
}
