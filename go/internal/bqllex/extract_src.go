package bqllex

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/jssrc"
)

// tok is the part of a token the grouping reads, the same for both languages.
type tok struct {
	lit  bool // a string literal
	text string
	line int  // 0-based
	subs bool // a JavaScript template with a ${...} substitution
	plus bool // + or +=
}

// fromJava reads the literals of Java text; base is added to every line (a code block inside a markdown file).
func fromJava(path, src string, base int) Found {
	lines, _ := javasrc.Lines(strings.NewReader(src))
	stripped, _ := javasrc.Strip(lines)
	var ts []tok
	for _, t := range javasrc.Tokens(stripped) {
		switch {
		case t.Kind == javasrc.TokLiteral && strings.HasPrefix(t.Text, `"`):
			ts = append(ts, tok{lit: true, text: javaText(t.Text), line: t.Line})
		case t.Kind == javasrc.TokPunct && t.Text == "+":
			ts = append(ts, tok{text: "+", line: t.Line, plus: true})
		default:
			ts = append(ts, tok{text: t.Text, line: t.Line})
		}
	}
	return group(path, ts, base, namesBql(src))
}

// fromJS reads the strings and templates of JavaScript text.
func fromJS(path, src string, base int) Found {
	lines, _ := javasrc.Lines(strings.NewReader(src))
	var ts []tok
	for _, t := range jssrc.Tokens(lines) {
		switch t.Kind {
		case jssrc.String:
			ts = append(ts, tok{lit: true, text: javasrc.Unescape(t.Text), line: t.Line})
		case jssrc.Template:
			ts = append(ts, tok{lit: true, text: t.Text, line: t.Line, subs: len(t.Subs) > 0})
		default:
			ts = append(ts, tok{text: t.Text, line: t.Line, plus: t.Kind == jssrc.Punct && (t.Text == "+" || t.Text == "+=")})
		}
	}
	return group(path, ts, base, namesBql(src))
}

// javaText is the text between the quotes of a "..." literal or the delimiters of a """ text block.
func javaText(lit string) string {
	if strings.HasPrefix(lit, `"""`) {
		return javasrc.Unescape(strings.TrimSuffix(strings.TrimPrefix(lit, `"""`), `"""`))
	}
	return javasrc.Unescape(strings.TrimSuffix(strings.TrimPrefix(lit, `"`), `"`))
}

// group joins each run of literals added to one another into one expression and keeps the ones that are queries. A
// run a + joins to anything else, or a template with a substitution, is built at run time: it counts as dynamic when
// its literal part already reads as a query, and is never lexed (a half query would fail on its cut).
func group(path string, ts []tok, base int, bareOK bool) Found {
	var f Found
	for i := 0; i < len(ts); i++ {
		if !ts[i].lit {
			continue
		}
		dynamic := i > 0 && ts[i-1].plus
		var b strings.Builder
		j := i
		for {
			b.WriteString(ts[j].text)
			dynamic = dynamic || ts[j].subs
			if j+2 < len(ts) && ts[j+1].plus && ts[j+2].lit {
				j += 2
				continue
			}
			break
		}
		dynamic = dynamic || (j+1 < len(ts) && ts[j+1].plus)
		if q, ok := queryOf(b.String(), bareOK); ok {
			if dynamic {
				f.Dynamic++
			} else {
				f.Queries = append(f.Queries, Query{File: path, Line: base + ts[i].line + 1, Text: q})
			}
		}
		i = j
	}
	return f
}
