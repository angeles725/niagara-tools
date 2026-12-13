// The three row scans of lint-spy-page (the rule itself is in spypage.go).

package spypage

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// row is one finding: the token index of its call and its message.
type row struct {
	at  int
	msg string
}

func waived(f *javasrc.File, line int) bool { return linescan.WaivedAbove(f, line, marker, false) }

// rootCall: toks[k:] starts `Spy . ROOT . <verb> (`; the verb's ( index, or -1.
func rootCall(toks []javasrc.Token, k int, verb string) int {
	if k+5 < len(toks) && toks[k].Text == "Spy" && toks[k+1].Text == "." && toks[k+2].Text == "ROOT" && toks[k+3].Text == "." &&
		toks[k+4].Text == verb && toks[k+5].Text == "(" {
		return k + 5
	}
	return -1
}

// firstArg is the token text of a call's first argument, joined.
func firstArg(toks []javasrc.Token, open int) string {
	rs := linescan.ArgRanges(toks, open)
	if len(rs) == 0 {
		return ""
	}
	var b strings.Builder
	for _, t := range toks[rs[0][0]:rs[0][1]] {
		b.WriteString(t.Text)
	}
	return b.String()
}

// rootRows: each Spy.ROOT.add whose class has no Spy.ROOT.remove of the same name in stopped or serviceStopped (or a method they call).
func rootRows(toks []javasrc.Token, decls []javasrc.Decl) []row {
	var seeds []int
	for i, d := range decls {
		if d.Name == "stopped" || d.Name == "serviceStopped" {
			seeds = append(seeds, i)
		}
	}
	removed := map[string]bool{} // class + "\x00" + name
	for i := range linescan.Reach(toks, decls, seeds) {
		for k := decls[i].Body[0]; k < decls[i].Body[1]; k++ {
			if open := rootCall(toks, k, "remove"); open >= 0 {
				removed[decls[i].Class+"\x00"+firstArg(toks, open)] = true
			}
		}
	}
	var out []row
	for k := range toks {
		open := rootCall(toks, k, "add")
		if open < 0 {
			continue
		}
		class, name := "", firstArg(toks, open)
		if i, ok := linescan.Enclosing(decls, k); ok {
			class = decls[i].Class
		}
		if !removed[class+"\x00"+name] {
			out = append(out, row{k, "spy-root-no-remove: Spy.ROOT.add(" + name + ", ...) has no Spy.ROOT.remove(" + name + ") in stopped() or serviceStopped(): " +
				"SpyDir.add appends the name to the index list each time, so a component that stops and starts leaves a duplicate row and a page " +
				"object that outlives it (SpyDir.java:40-56) -- remove the page in stopped()" + waive})
		}
	}
	return out
}

var csrf = map[string]bool{"addCsrfToken": true, "verifyNameAndCsrfToken": true, "getNameWithoutCsrfToken": true}

// csrfRows: each call of the 4.14 GET-link helpers.
func csrfRows(toks []javasrc.Token) []row {
	var out []row
	for k := 1; k+1 < len(toks); k++ {
		t := toks[k]
		if t.Kind != javasrc.TokIdent || !csrf[t.Text] || toks[k+1].Text != "(" || toks[k-1].Kind == javasrc.TokIdent && toks[k-1].Text != "return" {
			continue
		}
		out = append(out, row{k, "spy-csrf-helper: " + t.Text + "( builds the 4.14 GET-link gate; in 4.15.6.20 addCsrfToken throws UnsupportedOperationException " +
			"and the page fails when it is written (SpyWriter.java:169, :174, :200) -- a spy page shows state, and a change is a component action" + waive})
	}
	return out
}

var (
	setCall   = regexp.MustCompile(`^set[A-Z]`)
	fileCalls = map[string]bool{"write": true, "newBufferedWriter": true, "newOutputStream": true, "delete": true, "move": true, "copy": true}
	fileNew   = map[string]bool{"FileWriter": true, "FileOutputStream": true, "RandomAccessFile": true}
)

// mutationRows: a state-changing call inside write(SpyWriter) of a Spy or inside spy(SpyWriter).
func mutationRows(toks []javasrc.Token, decls []javasrc.Decl) []row {
	classes := javasrc.Classes(toks)
	var out []row
	for _, d := range decls {
		if !spyMethod(d, classes) {
			continue
		}
		for k := d.Body[0]; k+1 < d.Body[1]; k++ {
			if call := mutation(toks, k); call != "" {
				out = append(out, row{k, "spy-mutation: " + call + " inside " + d.Name + "(SpyWriter) of " + d.Class + ": a spy page never changes state; it is written " +
					"on the Jetty request thread for a super user, with no operator permission check and no audit record of a component action " +
					"-- show the state here and make the change a component action" + waive})
			}
		}
	}
	return out
}

func spyMethod(d javasrc.Decl, classes []javasrc.Class) bool {
	has := false
	for _, p := range d.Params {
		has = has || p == "SpyWriter"
	}
	if !has || len(d.Params) != 1 {
		return false
	}
	if d.Name == "spy" {
		return true
	}
	if d.Name != "write" {
		return false
	}
	if d.Anonymous {
		return d.Class == "Spy" || d.Class == "SpyDir"
	}
	for _, c := range classes {
		if c.Name == d.Class && (c.Extends == "Spy" || c.Extends == "SpyDir") {
			return true
		}
	}
	return false
}

// mutation names the state-changing call that starts at token k, or "".
func mutation(toks []javasrc.Token, k int) string {
	t, n := toks[k], toks[k+1]
	prev := func(i int) string {
		if k-i < 0 {
			return ""
		}
		return toks[k-i].Text
	}
	switch {
	case t.Kind != javasrc.TokIdent:
	case n.Text == "(" && setCall.MatchString(t.Text):
		return t.Text + "("
	case n.Text == "(" && (t.Text == "invoke" || t.Text == "post") && prev(1) == ".":
		return "." + t.Text + "("
	case n.Text == "(" && t.Text == "gc" && prev(1) == "." && (prev(2) == "System" || prev(2) == ")" && prev(3) == "(" && prev(4) == "getRuntime"):
		return "gc()"
	case n.Text == "(" && fileCalls[t.Text] && prev(1) == "." && prev(2) == "Files":
		return "Files." + t.Text + "("
	case n.Text == "(" && fileNew[t.Text] && prev(1) == "new":
		return "new " + t.Text + "("
	}
	return ""
}
