package javasrc

import "strings"

// Header is the package of a file's tokens ("" when it declares none) and its imports as written ("a.b.C",
// "a.b.*"); a static import names no type and is left out.
func Header(toks []Token) (pkg string, imports []string) {
	for k := 0; k+1 < len(toks); k++ {
		word := toks[k].Text
		if (word != "package" && word != "import") || (k > 0 && toks[k-1].Text != ";") || toks[k+1].Text == "static" {
			continue
		}
		var name strings.Builder
		for k++; k < len(toks) && toks[k].Text != ";"; k++ {
			name.WriteString(toks[k].Text)
		}
		k--
		if word == "package" {
			pkg = name.String()
		} else {
			imports = append(imports, name.String())
		}
	}
	return pkg, imports
}

// Head walks back over the modifiers and annotations before c's kind keyword, each annotation's parenthesized
// arguments skipped whole, and returns the index of the first of their tokens (c.At when there is none). It
// calls ident, when set, for each name outside those arguments.
func Head(toks []Token, c Class, ident func(i int)) int {
	for i := c.At - 1; i >= 0; i-- {
		switch t := toks[i]; {
		case t.Text == ")":
			i = max(OpenOf(toks, i), 0)
		case t.Kind == TokIdent:
			if ident != nil {
				ident(i)
			}
		case t.Text != "@" && t.Text != ".":
			return i + 1
		}
	}
	return 0
}

// qualifiedName is the (possibly qualified) type name starting at toks[i], type arguments left out.
func qualifiedName(toks []Token, i int) string {
	var parts []string
	for ; i < len(toks) && toks[i].Kind == TokIdent; i += 2 {
		parts = append(parts, toks[i].Text)
		if i+1 >= len(toks) || toks[i+1].Text != "." {
			break
		}
	}
	return strings.Join(parts, ".")
}
