// Whether a call with the right number of arguments can be to a deprecated entry: an overload of the same arity that the
// lists do not name may be the one called. Only a Collection parameter is checked, where an array or a class is common
// (new Array<>(X.class) is Array(Class), not the deprecated Array(Collection)).

package deprecatedapi

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

type fit int

const (
	no     fit = iota // another overload
	unsure            // the argument's type cannot be known from the file
	yes
)

var collections = map[string]bool{"Collection": true, "List": true, "Set": true, "SortedSet": true, "Queue": true,
	"Deque": true, "ArrayList": true, "LinkedList": true, "HashSet": true, "LinkedHashSet": true, "TreeSet": true,
	"Vector": true, "ArrayDeque": true}

const array = "[]"

// fits judges the call whose ( is at open against the parameter types of an entry of the same arity.
func fits(toks []javasrc.Token, open int, params []string) fit {
	out := yes
	for i, arg := range arguments(toks, open) {
		if i >= len(params) || !strings.HasPrefix(params[i], "Collection") {
			continue
		}
		switch t := argType(toks, open, arg); {
		case t == array || t == "Class":
			return no
		case !collections[t]:
			out = unsure
		}
	}
	return out
}

// arguments are the token ranges of the top-level arguments of the call whose ( is at open.
func arguments(toks []javasrc.Token, open int) [][]javasrc.Token {
	end := min(linescan.CloseParen(toks, open), len(toks))
	var out [][]javasrc.Token
	from, depth := open+1, 0
	for k := from; k < end; k++ {
		switch toks[k].Text {
		case "(", "[", "{", "<":
			depth++
		case ")", "]", "}":
			depth--
		case ">":
			if toks[k-1].Text != "-" { // not the arrow of a lambda
				depth--
			}
		case ",":
			if depth == 0 {
				out, from = append(out, toks[from:k]), k+1
			}
		}
	}
	if from < end {
		out = append(out, toks[from:end])
	}
	return out
}

// argType is what the file shows about an argument: "Class" for a class literal, array, the type name of a `new` or of a
// declared name, "" for anything else.
func argType(toks []javasrc.Token, call int, a []javasrc.Token) string {
	n := len(a)
	switch {
	case n >= 3 && a[n-1].Text == "class" && a[n-2].Text == ".":
		return "Class"
	case n >= 2 && a[0].Text == "new":
		name := ""
		for k := 1; k < n && a[k].Text != "(" && a[k].Text != "<"; k++ {
			if a[k].Text == "[" {
				return array
			}
			name = a[k].Text
		}
		return name
	case n == 1 && a[0].Kind == javasrc.TokIdent:
		return declaredType(toks, call, a[0].Text)
	case n == 3 && a[0].Text == "this" && a[1].Text == ".":
		return declaredType(toks, call, a[2].Text)
	}
	return ""
}

// declaredType is the type of the declaration of name nearest before token at (else the first after it): its last name,
// or array; "" when the file does not declare it.
func declaredType(toks []javasrc.Token, at int, name string) string {
	found := ""
	for k := 1; k+1 < len(toks) && (k < at || found == ""); k++ {
		if toks[k].Text != name || !strings.Contains("=;,):[", toks[k+1].Text) {
			continue
		}
		t := ""
		switch p := toks[k-1]; {
		case p.Text == "]":
			t = array
		case p.Text == ">":
			for depth, j := 0, k-1; j > 0; j-- {
				if toks[j].Text == ">" {
					depth++
				} else if toks[j].Text == "<" {
					if depth--; depth == 0 {
						t = toks[j-1].Text
						break
					}
				}
			}
		case p.Kind == javasrc.TokIdent && p.Text != "return" && p.Text != "new":
			t = p.Text
		}
		if t != "" && toks[k+1].Text == "[" {
			t = array // the C form: String a[]
		}
		if t != "" {
			found = t
		}
	}
	return found
}
