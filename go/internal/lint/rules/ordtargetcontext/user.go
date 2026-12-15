package ordtargetcontext

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

type userRead struct {
	line                int
	class, method, expr string
	async               string // the ASYNC action this handler runs, or ""
}

// userReads lists, in each do<Action> and changed body, the calls on cx.getUser() (a receiver named cx, ctx or context) or on a
// bare getUser() that no null test of that Context or of getUser() precedes in the method, one per line.
func userReads(toks []javasrc.Token, decls []javasrc.Decl) []userRead {
	var out []userRead
	async := asyncHandlers(toks, decls)
	for _, d := range decls {
		if d.Name != "changed" && !(strings.HasPrefix(d.Name, "do") && len(d.Name) > 2 && d.Name[2] >= 'A' && d.Name[2] <= 'Z') {
			continue
		}
		seen := map[int]bool{}
		for k := d.Body[0]; k+4 < d.Body[1]; k++ {
			if toks[k].Text != "getUser" || toks[k+1].Text != "(" || toks[k+2].Text != ")" || toks[k+3].Text != "." || seen[toks[k].Line] {
				continue
			}
			recv, expr := "", "getUser()"
			if toks[k-1].Text == "." {
				recv = toks[k-2].Text
				if l := strings.ToLower(recv); l != "cx" && l != "ctx" && l != "context" {
					continue
				}
				expr = recv + ".getUser()"
			}
			if !nullTested(toks, d.Body[0], k, recv) {
				seen[toks[k].Line] = true
				out = append(out, userRead{toks[k].Line, d.Class, d.Name, expr, async[d.Body[0]]})
			}
		}
	}
	return out
}

// nullTested: before token to, the method compares the Context (the name recv, when it has one) or getUser() with null, or
// passes it to nonNull, isNull or requireNonNull.
func nullTested(toks []javasrc.Token, from, to int, recv string) bool {
	is := func(i int) bool { // toks[i] starts the compared thing: recv, or getUser()
		return i >= from && i < to && (recv != "" && toks[i].Text == recv || toks[i].Text == "getUser" && i+2 < to && toks[i+1].Text == "(" && toks[i+2].Text == ")")
	}
	for k := from; k < to; k++ {
		switch toks[k].Text {
		case "null":
			if k >= 2 && (toks[k-1].Text == "=" && (toks[k-2].Text == "=" || toks[k-2].Text == "!")) {
				if j := k - 3; j >= from && (is(j) || toks[j].Text == ")" && j >= 2 && is(j-2)) {
					return true
				}
			}
			if k+2 < to && (toks[k+1].Text == "!" || toks[k+1].Text == "=") && toks[k+2].Text == "=" && is(k+3) {
				return true
			}
		case "nonNull", "isNull", "requireNonNull":
			if k+2 < to && toks[k+1].Text == "(" && is(k+2) {
				return true
			}
		}
	}
	return false
}
