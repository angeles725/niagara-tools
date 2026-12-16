package apiinventory

import (
	"bytes"
	"io"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

func bytesReader(b []byte) io.Reader { return bytes.NewReader(b) }

// site is a name or a call at a 1-based line of its file.
type site struct {
	name string
	line int
}

// fileScan is what one file uses: every import as written (a.b.C, a.b.*, a static one with its member), every com.tridium name (an
// import or a fully qualified use in code) and every reflection call.
type fileScan struct {
	path    string
	imports []site
	classes []site // explicit import targets; static imports name the owner, not the member
	tridium []site
	reflect []site
}

// reflectNames are the methods that are reflection whatever their arguments; argNames only when called with an argument (a servlet
// request's getMethod() takes none).
var (
	reflectNames = map[string]bool{"loadClass": true, "getDeclaredMethod": true, "getDeclaredMethods": true, "getDeclaredField": true,
		"getDeclaredFields": true, "getDeclaredConstructor": true, "getDeclaredConstructors": true, "setAccessible": true}
	argNames = map[string]bool{"getMethod": true, "getField": true, "getConstructor": true}
)

// scan reads one file's tokens.
func scan(f *javasrc.File, checkPages bool) fileScan {
	toks := javasrc.Tokens(f.Stripped())
	out := fileScan{path: f.Path}
	seen := map[site]bool{}
	for k := 0; k < len(toks); k++ {
		t := toks[k]
		switch {
		case t.Kind == javasrc.TokIdent && t.Text == "import" && (k == 0 || toks[k-1].Text == ";" || toks[k-1].Text == "}"):
			j := k + 1
			static := j < len(toks) && toks[j].Text == "static"
			if static {
				j++
			}
			var b strings.Builder
			for ; j < len(toks) && toks[j].Text != ";"; j++ {
				b.WriteString(toks[j].Text)
			}
			s := site{b.String(), t.Line + 1}
			out.imports = append(out.imports, s)
			if checkPages {
				if name := pageClass(s.name, static); name != "" {
					out.classes = append(out.classes, site{name, s.line})
				}
			}
			if strings.HasPrefix(s.name, "com.tridium.") {
				out.tridium = append(out.tridium, s)
			}
			k = j
		case t.Text == "package" && (k == 0 || toks[k-1].Text == ";" || toks[k-1].Text == "}"):
			for k < len(toks) && toks[k].Text != ";" {
				k++
			}
		case t.Text == "com" && (k == 0 || toks[k-1].Text != ".") && k+2 < len(toks) && toks[k+1].Text == "." && toks[k+2].Text == "tridium":
			name, j := "com", k+1
			for ; j+1 < len(toks) && toks[j].Text == "." && toks[j+1].Kind == javasrc.TokIdent; j += 2 {
				name += "." + toks[j+1].Text
			}
			if name != "com.tridium" {
				out.tridium = append(out.tridium, site{name, t.Line + 1})
			}
			k = j - 1
		case t.Kind == javasrc.TokIdent && k+1 < len(toks) && toks[k+1].Text == "(":
			call := ""
			dotted := k > 0 && toks[k-1].Text == "."
			switch {
			case t.Text == "forName" && dotted && k > 1 && toks[k-2].Text == "Class":
				call = "Class.forName("
			case dotted && reflectNames[t.Text], dotted && argNames[t.Text] && k+2 < len(toks) && toks[k+2].Text != ")":
				call = "." + t.Text + "("
			}
			if s := (site{call, t.Line + 1}); call != "" && !seen[s] {
				seen[s] = true
				out.reflect = append(out.reflect, s)
			}
		}
	}
	return out
}
