package typespec

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/jssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// javaContext are the names whose arguments are type specs: the registry lookups, the agent annotation and its array.
var javaContext = map[string]bool{"getType": true, "loadType": true, "getTypeInfo": true, "AgentOn": true,
	"BTypeSpec": true, "TypeSpec": true,
	"types": true, "getAgents": true}

// scriptContext are the BajaScript calls whose argument is a type spec.
var scriptContext = map[string]bool{"$": true, "getType": true, "hasType": true, "isType": true}

// specs are the module:Type pairs of one string literal's text: the whole text, or the type of each BQL from clause.
// strong is true for a from clause; a whole-string spec takes the strength of its context.
func specs(text string, ctx bool) (out [][3]string) {
	if m := specRe.FindStringSubmatch(text); m != nil {
		return [][3]string{{m[1], m[2], boolStr(ctx)}}
	}
	for _, m := range fromRe.FindAllStringSubmatch(text, -1) {
		out = append(out, [3]string{m[1], m[2], "1"})
	}
	return out
}

func boolStr(b bool) string {
	if b {
		return "1"
	}
	return ""
}

// java reads the string literals of a Java file as tokens (a comment never matches).
func (r rule) java(f *javasrc.File) []lint.Finding {
	toks := javasrc.Tokens(f.Stripped())
	var out []lint.Finding
	for k, t := range toks {
		quoted := strings.HasPrefix(t.Text, `"`) && !strings.HasPrefix(t.Text, `"""`)
		if t.Kind != javasrc.TokLiteral || !quoted || len(t.Text) < 2 {
			continue
		}
		ctx := false
		for j := k - 1; j >= 0 && j >= k-30 && toks[j].Text != ";"; j-- {
			if toks[j].Kind == javasrc.TokIdent && javaContext[toks[j].Text] {
				ctx = true
				break
			}
		}
		for _, s := range specs(t.Text[1:len(t.Text)-1], ctx) {
			fds := r.judgeAll(f.Path, s[0], s[1], s[2] != "", t.Line+1)
			if len(fds) > 0 && !linescan.WaivedAbove(f, t.Line, marker, false) {
				out = append(out, fds...)
			}
		}
	}
	return out
}

// script reads the string literals of a script file as tokens.
func (r rule) script(f *javasrc.File) []lint.Finding {
	toks := jssrc.Tokens(f.Raw)
	var out []lint.Finding
	for k, t := range toks {
		if t.Kind != jssrc.String {
			continue
		}
		ctx := false
		for j := k - 1; j >= 0 && j >= k-6 && toks[j].Text != ";"; j-- {
			if toks[j].Kind == jssrc.Ident && scriptContext[toks[j].Text] {
				ctx = true
				break
			}
		}
		for _, s := range specs(t.Text, ctx) {
			fds := r.judgeAll(f.Path, s[0], s[1], s[2] != "", t.Line+1)
			if len(fds) > 0 && !linescan.WaivedAbove(f, t.Line, marker, false) {
				out = append(out, fds...)
			}
		}
	}
	return out
}
