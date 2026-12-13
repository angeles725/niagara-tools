package noauditvisible

import "github.com/angeles725/niagara-tools/go/internal/javasrc"

// slot is one declared slot: an annotation or a newAction( / newProperty( call.
type slot struct {
	action bool     // an action, else a property
	name   string   // the name literal of an annotation, "" for a call or a non-literal name
	call   bool     // declared by a newAction( / newProperty( call
	line   int      // the 0-based line of the "@" or of the call
	flags  []string // every identifier of the flags value
}

func (s slot) has(flag string) bool {
	for _, f := range s.flags {
		if f == flag {
			return true
		}
	}
	return false
}

// label names the slot in a row.
func (s slot) label() string {
	kind, fn := "a property", "newProperty()"
	if s.action {
		kind, fn = "an action", "newAction()"
	}
	switch {
	case s.call:
		return kind + " declared with " + fn
	case s.name == "":
		return kind
	case s.action:
		return "the visible action \"" + s.name + "\""
	}
	return "the property \"" + s.name + "\""
}

// slots finds the annotation and call forms in source order.
func slots(toks []javasrc.Token) []slot {
	var out []slot
	for i, t := range toks {
		if t.Kind != javasrc.TokIdent || i+1 >= len(toks) || toks[i+1].Text != "(" {
			continue
		}
		switch t.Text {
		case "NiagaraAction", "NiagaraProperty":
			if at := annotationStart(toks, i); at >= 0 {
				s := slot{action: t.Text == "NiagaraAction", line: toks[at].Line}
				s.name, s.flags = attributes(toks, i+2)
				out = append(out, s)
			}
		case "newAction", "newProperty":
			s := slot{action: t.Text == "newAction", call: true, line: t.Line}
			for k, depth := i+2, 1; k < len(toks) && depth > 0; k++ {
				switch x := toks[k]; {
				case x.Text == "(" || x.Text == "{":
					depth++
				case x.Text == ")" || x.Text == "}":
					depth--
				case x.Text == "," && depth == 1:
					depth = 0
				case x.Kind == javasrc.TokIdent && depth == 1:
					s.flags = append(s.flags, x.Text)
				}
			}
			out = append(out, s)
		}
	}
	return out
}

// annotationStart is the index of the "@" that starts the annotation whose name is toks[i] (a qualified name walks
// back over its dots), or -1 for a type reference or a declaration.
func annotationStart(toks []javasrc.Token, i int) int {
	for j := i - 1; j >= 0; j -= 2 {
		switch {
		case toks[j].Text == "@":
			return j
		case toks[j].Text != "." || j == 0 || toks[j-1].Kind != javasrc.TokIdent:
			return -1
		}
	}
	return -1
}

// attributes reads the arguments after the "(" at toks[from-1]: the name literal and the flags identifiers.
func attributes(toks []javasrc.Token, from int) (name string, flags []string) {
	depth, key := 1, ""
	for k := from; k < len(toks) && depth > 0; k++ {
		switch t := toks[k]; {
		case t.Text == "(" || t.Text == "{" || t.Text == "[":
			depth++
		case t.Text == ")" || t.Text == "}" || t.Text == "]":
			depth--
		case depth == 1 && t.Kind == javasrc.TokIdent && k+1 < len(toks) && toks[k+1].Text == "=" && (k+2 >= len(toks) || toks[k+2].Text != "="):
			key = t.Text
		case key == "name" && depth == 1 && t.Kind == javasrc.TokLiteral && len(t.Text) >= 2 && t.Text[0] == '"':
			name = t.Text[1 : len(t.Text)-1]
		case key == "flags" && t.Kind == javasrc.TokIdent:
			flags = append(flags, t.Text)
		}
	}
	return name, flags
}
