package javasrc

import (
	"slices"
	"strings"
)

// Field is one field declaration directly in a class body; a declaration of several names is its first.
type Field struct {
	Static bool   // declared static
	Type   string // the declared type as written ("Set<String>", "java.util.List<String>", "String[]")
	Name   string // the first declared name
	Line   int    // the 0-based line of the name token
	Init   [2]int // the initializer's token range, every declarator's; empty when there is none
}

// fieldModifier are the keywords that may precede a field's type.
var fieldModifier = map[string]bool{"public": true, "protected": true, "private": true, "static": true, "final": true,
	"transient": true, "volatile": true}

// Fields finds the fields declared directly in the class body body (a Class.Body): a method, a constructor,
// an initializer block and a nested type are skipped whole, so their own declarations are never returned.
// An enum's constant list is not a field.
func Fields(toks []Token, body [2]int) []Field {
	var out []Field
	start, paren := body[0], 0
	for j := body[0]; j < body[1]; j++ {
		switch toks[j].Text {
		case "(":
			paren++
		case ")":
			paren--
		case ";":
			if paren == 0 {
				if f, ok := field(toks, start, j); ok {
					out = append(out, f)
				}
				start = j + 1
			}
		case "{":
			if paren == 0 && !slices.ContainsFunc(toks[start:j], func(t Token) bool { return t.Text == "=" }) { // a member body, not an initializer
				j = CloseOf(toks, j)
				start = j + 1
			} else {
				j = CloseOf(toks, j) // an array or anonymous-class initializer: the declaration goes on
			}
		}
	}
	return out
}

// field reads toks[start:end] (one member up to its ";") as a field declaration.
func field(toks []Token, start, end int) (Field, bool) {
	var f Field
	i := start
	for i < end {
		switch t := toks[i]; {
		case t.Text == "@" && i+1 < end:
			i = skipAnnotation(toks, i, end)
		case fieldModifier[t.Text]:
			f.Static = f.Static || t.Text == "static"
			i++
		default:
			goto typ
		}
	}
typ:
	angle, typeStart := 0, i
	for ; i < end; i++ {
		t := toks[i]
		switch t.Text {
		case "<":
			angle++
		case ">":
			angle--
		case "(":
			return Field{}, false // a method or constructor without a body, or an enum constant
		}
		if angle == 0 && i > typeStart && t.Kind == TokIdent && i+1 <= end &&
			(i+1 == end || toks[i+1].Text == "=" || toks[i+1].Text == "," || toks[i+1].Text == "[") {
			break
		}
	}
	if i >= end || i == typeStart {
		return Field{}, false
	}
	f.Type, f.Name, f.Line = joinType(toks[typeStart:i]), toks[i].Text, toks[i].Line
	for k := i + 1; k < end; k++ {
		if toks[k].Text == "=" {
			f.Init = [2]int{k + 1, end}
			break
		}
	}
	return f, true
}

// skipAnnotation is the index after the annotation at toks[i] ("@" Name[.Name]... [(...)]).
func skipAnnotation(toks []Token, i, end int) int {
	i++
	for i < end && toks[i].Kind == TokIdent {
		i++
		if i < end && toks[i].Text == "." {
			i++
			continue
		}
		break
	}
	if i < end && toks[i].Text == "(" {
		return min(CloseOf(toks[:end], i)+1, end)
	}
	return i
}

// joinType writes type tokens back as source: no spaces, ", " after a comma.
func joinType(ts []Token) string {
	var b strings.Builder
	for _, t := range ts {
		b.WriteString(t.Text)
		if t.Text == "," {
			b.WriteString(" ")
		}
	}
	return b.String()
}
