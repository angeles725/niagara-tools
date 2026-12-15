package migrationreadiness

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// scanJava reads one file's tokens and returns its uses, one per category and line, in token order.
func scanJava(f *javasrc.File) []hit {
	toks := javasrc.Tokens(f.Stripped())
	var out []hit
	seen := map[hit]bool{}
	add := func(tok int, cat, msg string) {
		key := hit{line: toks[tok].Line + 1, cat: cat}
		if !seen[key] {
			seen[key] = true
			out = append(out, hit{line: key.line, cat: cat, msg: msg})
		}
	}
	bajaLit := bajaLiteral(toks)
	threads := threadVars(toks)
	for k, t := range toks {
		switch {
		case t.Kind == javasrc.TokLiteral:
			name := strings.Trim(t.Text, `"`)
			if strings.HasPrefix(t.Text, `"`) && internalName(strings.Split(name, "."), false) {
				add(k, catInternal, internalMsg(name))
			}
		case t.Kind == javasrc.TokIdent && (k == 0 || toks[k-1].Text != "."):
			parts, end := chainAt(toks, k)
			if cat, msg := classify(parts, end < len(toks) && toks[end].Text == "(", afterImport(toks, k)); cat != "" {
				add(k, cat, msg)
			}
			if t.Text == "finalize" && k > 0 && toks[k-1].Text == "void" && end < len(toks) && toks[end].Text == "(" {
				add(k, catFinalize, finalizeMsg)
			}
		case t.Text == "." && k+2 < len(toks) && toks[k+2].Text == "(":
			if cat, msg := dotCall(toks, k, bajaLit, threads); cat != "" {
				add(k, cat, msg)
			}
		}
	}
	return out
}

// chainAt reads the dotted name that starts at toks[k] (a.b.c) and returns its parts and the index after it.
func chainAt(toks []javasrc.Token, k int) ([]string, int) {
	parts := []string{toks[k].Text}
	j := k + 1
	for j+1 < len(toks) && toks[j].Text == "." && toks[j+1].Kind == javasrc.TokIdent {
		parts = append(parts, toks[j+1].Text)
		j += 2
	}
	return parts, j
}

// afterImport: the name at toks[k] is the one an import or an import static names.
func afterImport(toks []javasrc.Token, k int) bool {
	if k > 0 && toks[k-1].Text == "static" {
		k--
	}
	return k > 0 && toks[k-1].Text == "import"
}

// bajaLiteral is the first string literal that names a javax.baja or com.tridium class or package, or "".
func bajaLiteral(toks []javasrc.Token) string {
	for _, t := range toks {
		if strings.HasPrefix(t.Text, `"javax.baja.`) || strings.HasPrefix(t.Text, `"com.tridium.`) {
			return t.Text
		}
	}
	return ""
}

// threadVars are the names the file declares as a Thread (a field, a local or a parameter).
func threadVars(toks []javasrc.Token) map[string]bool {
	out := map[string]bool{}
	for k := 0; k+2 < len(toks); k++ {
		if toks[k].Text == "Thread" && toks[k+1].Kind == javasrc.TokIdent && strings.Contains(";=,)", toks[k+2].Text) {
			out[toks[k+1].Text] = true
		}
	}
	return out
}

var declared = map[string]bool{"getDeclaredField": true, "getDeclaredFields": true, "getDeclaredMethod": true,
	"getDeclaredMethods": true, "getDeclaredConstructor": true, "getDeclaredConstructors": true}

var threadCalls = map[string]bool{"stop": true, "suspend": true, "resume": true}

// dotCall classifies the call `.name(` whose dot is toks[k].
func dotCall(toks []javasrc.Token, k int, bajaLit string, threads map[string]bool) (string, string) {
	name := toks[k+1].Text
	switch {
	case name == "setAccessible" && k+3 < len(toks) && toks[k+3].Text == "true":
		return catReflect, setAccessibleMsg
	case declared[name] && bajaLit != "":
		return catReflect, declaredMsg(name+"(", bajaLit)
	case threadCalls[name] && k > 0:
		recv := toks[k-1]
		if recv.Kind == javasrc.TokIdent && threads[recv.Text] {
			return catThread, threadMsg(recv.Text + "." + name + "(")
		}
		if recv.Text == ")" && k >= 5 && toks[k-2].Text == "(" && toks[k-3].Text == "currentThread" &&
			toks[k-5].Text == "Thread" {
			return catThread, threadMsg("Thread.currentThread()." + name + "(")
		}
	}
	return "", ""
}
