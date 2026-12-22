package charsetdefault

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// byteCalls are the calls whose result is a byte[] the rule recognizes as a new String argument.
var byteCalls = map[string]bool{"getBytes": true, "toByteArray": true, "readAllBytes": true}

// isBytes: the argument is one name declared as a byte array, or ends with a call to a byte-array method.
func isBytes(arg []javasrc.Token, names map[string]bool) bool {
	if len(arg) == 1 {
		return arg[0].Kind == javasrc.TokIdent && names[arg[0].Text]
	}
	n := len(arg)
	if n >= 3 && arg[n-1].Text == ")" {
		j := javasrc.OpenOf(arg, n-1)
		return j > 0 && byteCalls[arg[j-1].Text] && (j == 1 || arg[j-2].Text == ".")
	}
	return false
}

// declared maps each name the file declares to the set of its declared types: "<Type> name", "<Type>[] name",
// "<Type>... name" and the C-style "<Type> name[]" (a [] on either side makes the type "<Type>[]"), each followed by
// =, ;, ,, ) or :. Both halves of a name's typing read the same forms, so a name typed byte[] in one method and char[]
// in another (in either declarator style) holds two types. The scan is file-wide: a type is the declared simple name
// (java.lang.String is String); generic and qualified-by-generic types are not read.
func declared(toks []javasrc.Token) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for k := 0; k+1 < len(toks); k++ {
		t := toks[k]
		if t.Kind != javasrc.TokIdent || notTypes[t.Text] {
			continue
		}
		j, arr := k+1, false
		for {
			switch {
			case at(toks, j, "[") && at(toks, j+1, "]"):
				j, arr = j+2, true
				continue
			case at(toks, j, ".") && at(toks, j+1, ".") && at(toks, j+2, "."):
				j, arr = j+3, true
				continue
			}
			break
		}
		if j >= len(toks) || toks[j].Kind != javasrc.TokIdent || notTypes[toks[j].Text] {
			continue
		}
		name := toks[j].Text
		for j++; at(toks, j, "[") && at(toks, j+1, "]"); j += 2 {
			arr = true
		}
		if j >= len(toks) {
			continue
		}
		switch toks[j].Text {
		case "=", ";", ",", ")", ":":
			typ := t.Text
			if arr {
				typ += "[]"
			}
			if out[name] == nil {
				out[name] = map[string]bool{}
			}
			out[name][typ] = true
		}
	}
	return out
}

// only is the set of names whose one declared type is typ.
func only(decls map[string]map[string]bool, typ string) map[string]bool {
	names := map[string]bool{}
	for n, types := range decls {
		if len(types) == 1 && types[typ] {
			names[n] = true
		}
	}
	return names
}

// notTypes are keywords that can stand before a name the way a type does ("return x;", "throw e;").
var notTypes = map[string]bool{"return": true, "throw": true, "new": true, "case": true, "else": true, "do": true,
	"assert": true, "yield": true, "goto": true, "package": true, "import": true, "break": true, "continue": true,
	"this": true, "super": true, "default": true, "instanceof": true}

// stringFactories are String's static methods that return a String (String.valueOf(x).getBytes()).
var stringFactories = map[string]bool{"valueOf": true, "format": true, "join": true, "copyValueOf": true}

// parenKeyword are the keywords that can stand right before a parenthesized expression ("return (s + x)"): the
// "(" after one opens an expression, not a call's argument list.
var parenKeyword = map[string]bool{"return": true, "throw": true, "case": true, "assert": true, "yield": true,
	"else": true, "do": true}

// stringReceiver reports whether the expression that ends at toks[end] (the token before ".getBytes") is provably a
// String: a string literal; a name, or this.<name>, the file declares only as String; a toString() call; a
// String.valueOf/format/join/copyValueOf call; or a parenthesized expression holding a string literal and a +. Any
// other receiver (a custom getBytes(), an unknown method's result, another object's field) is not judged.
func stringReceiver(toks []javasrc.Token, end int, strs map[string]bool) bool {
	t := toks[end]
	switch {
	case t.Kind == javasrc.TokLiteral:
		return strings.HasPrefix(t.Text, `"`)
	case t.Kind == javasrc.TokIdent:
		if end >= 1 && toks[end-1].Text == "." && !(end >= 2 && toks[end-2].Text == "this") {
			return false
		}
		return strs[t.Text]
	case t.Text != ")":
		return false
	}
	open := javasrc.OpenOf(toks, end)
	// Mutation: CD-keyword-paren -- reading return/throw/assert before "(" as a method name skips (s + "!").getBytes()
	if open < 1 || toks[open-1].Kind != javasrc.TokIdent || parenKeyword[toks[open-1].Text] {
		return open >= 0 && concatenates(toks[open+1:end])
	}
	fn := toks[open-1].Text
	switch {
	case fn == "toString" && open+1 == end:
		return true
	case stringFactories[fn] && open >= 3 && toks[open-2].Text == "." && toks[open-3].Text == "String":
		return true
	}
	return false
}

// concatenates reports whether the expression holds a string literal and a +, both outside any bracket.
func concatenates(expr []javasrc.Token) bool {
	lit, plus, depth := false, false, 0
	for _, t := range expr {
		switch t.Text {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
		case "+":
			plus = plus || depth == 0
		}
		lit = lit || (depth == 0 && t.Kind == javasrc.TokLiteral && strings.HasPrefix(t.Text, `"`))
	}
	return lit && plus
}
