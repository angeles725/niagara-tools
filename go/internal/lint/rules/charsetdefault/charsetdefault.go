// Package charsetdefault is lint-charset-default: text bytes encoded or decoded with the platform default charset.
// METHODOLOGY.md § rt (components) makes text bytes name their charset (corpus B1419 §1419.4 row c): the default is
// the host's (cp1252 on a Windows station, UTF-8 on a JACE), so the same module writes different bytes per host.
// toolbelt/lint-charset-default.sh is the wrapper and its header is the user-facing contract.
//
// A per-file rule over *.java, read as javasrc tokens (comments blanked, a literal one token), so a comment or a
// string never matches. Rows: CD1 a no-argument getBytes() on a provable String (stringReceiver); CD2 a new String with one or three arguments whose first
// argument is a byte array (a name declared byte[] / byte...[] in the file, or a getBytes / toByteArray /
// readAllBytes call); CD3 a one-argument InputStreamReader / OutputStreamWriter; CD4 any FileReader / FileWriter
// (Java 8 has no charset overload for them). A new String over a char[] or a String is not judged.
package charsetdefault

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-charset-default"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Usage:      "usage: lint-charset-default.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const (
	where = " (METHODOLOGY.md § rt (components))"
	cd1   = "CD1 getBytes() with no charset encodes with the platform default: pass StandardCharsets.UTF_8" + where
	cd2   = "CD2 new String(byte[]) with no charset decodes with the platform default: pass StandardCharsets.UTF_8" + where
	cd3   = "CD3 new %s with no charset uses the platform default: pass StandardCharsets.UTF_8 as the second argument" + where
	cd4r  = "CD4 new FileReader has no charset parameter on Java 8: use new InputStreamReader(new FileInputStream(f), StandardCharsets.UTF_8) or Files.newBufferedReader(path, StandardCharsets.UTF_8)" + where
	cd4w  = "CD4 new FileWriter has no charset parameter on Java 8: use new OutputStreamWriter(new FileOutputStream(f), StandardCharsets.UTF_8) or Files.newBufferedWriter(path, StandardCharsets.UTF_8)" + where
)

// Check reports each pattern once per occurrence, at the line of its getBytes or new.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := f.Tokens()
	decls := declared(toks)
	bytes, strs := only(decls, "byte[]"), only(decls, "String")
	var out []lint.Finding
	add := func(t javasrc.Token, msg string) { out = append(out, lint.Finding{Line: t.Line + 1, Msg: msg}) }
	for k, t := range toks {
		switch {
		case t.Text == "getBytes" && k > 1 && toks[k-1].Text == "." && at(toks, k+1, "(") && at(toks, k+2, ")") &&
			stringReceiver(toks, k-2, strs):
			add(t, cd1)
		case t.Text == "new" && t.Kind == javasrc.TokIdent:
			name, open := typeName(toks, k+1)
			if open < 0 {
				continue
			}
			args := arguments(toks, open)
			switch name {
			case "String":
				if (len(args) == 1 || len(args) == 3) && isBytes(args[0], bytes) {
					add(t, cd2)
				}
			case "InputStreamReader":
				if len(args) == 1 {
					add(t, fmt.Sprintf(cd3, "InputStreamReader(in)"))
				}
			case "OutputStreamWriter":
				if len(args) == 1 {
					add(t, fmt.Sprintf(cd3, "OutputStreamWriter(out)"))
				}
			case "FileReader":
				add(t, cd4r)
			case "FileWriter":
				add(t, cd4w)
			}
		}
	}
	return out, nil
}

func at(toks []javasrc.Token, k int, text string) bool { return k < len(toks) && toks[k].Text == text }

// typeName reads the (possibly qualified) class name after new and returns its last segment and the index of the
// "(" that follows it; -1 when no "(" follows (an array creation, a generic or anything else).
func typeName(toks []javasrc.Token, k int) (string, int) {
	name := ""
	for k < len(toks) && toks[k].Kind == javasrc.TokIdent {
		name = toks[k].Text
		if !at(toks, k+1, ".") {
			break
		}
		k += 2
	}
	if name == "" || !at(toks, k+1, "(") {
		return "", -1
	}
	return name, k + 1
}

// arguments splits the argument list that opens at toks[open] ("(") into its top-level arguments.
func arguments(toks []javasrc.Token, open int) [][]javasrc.Token {
	var args [][]javasrc.Token
	depth, start := 0, open+1
	for j := open; j < len(toks); j++ {
		switch toks[j].Text {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
			if depth == 0 {
				if j > start {
					args = append(args, toks[start:j])
				}
				return args
			}
		case ",":
			if depth == 1 {
				args = append(args, toks[start:j])
				start = j + 1
			}
		}
	}
	return nil // unbalanced: not judged
}
