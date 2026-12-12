// The token scans of lint-edge-seed: the methods reachable from the entries, the assignments, the edge tests and the waiver
// comment (the rule itself is in edgeseed.go).

package edgeseed

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// reachable is the names of the entry methods among mine and of the methods of mine they call by simple name.
func reachable(toks []javasrc.Token, mine []javasrc.Decl) map[string]bool {
	own := map[string]bool{}
	for _, d := range mine {
		own[d.Name] = true
	}
	out := map[string]bool{}
	for _, d := range mine {
		if !entries[d.Name] {
			continue
		}
		out[d.Name] = true
		body := toks[d.Body[0]:d.Body[1]]
		for k := 0; k+1 < len(body); k++ {
			if body[k].Kind == javasrc.TokIdent && body[k+1].Text == "(" && own[body[k].Text] && (k == 0 || body[k-1].Text != "." || k >= 2 && body[k-2].Text == "this") {
				out[body[k].Text] = true
			}
		}
	}
	return out
}

// assigns: body holds `name = value` (or this.name = value), not `==`.
func assigns(body []javasrc.Token, name string) bool {
	for k := 0; k+2 < len(body); k++ {
		if body[k].Text != name || body[k+1].Text != "=" || body[k+2].Text == "=" {
			continue
		}
		if k == 0 || body[k-1].Text != "." || k >= 2 && body[k-2].Text == "this" {
			return true
		}
	}
	return false
}

// edgeTest finds the first use of the field name in body as an edge memory; line is 0-based.
func edgeTest(body []javasrc.Token, name string) (line int, kind string, ok bool) {
	for k, t := range body {
		if t.Kind != javasrc.TokIdent || t.Text != name {
			continue
		}
		s := k // the start of the operand: this.F is one operand
		if k >= 1 && body[k-1].Text == "." {
			if k < 2 || body[k-2].Text != "this" {
				continue // other.F is another object's field
			}
			s = k - 2
		}
		if kind := classify(body, s, k); kind != "" {
			return t.Line, kind, true
		}
	}
	return 0, "", false
}

// classify names the edge test the operand at body[s..k] stands in, "" when it stands in none.
func classify(body []javasrc.Token, s, k int) string {
	neg := s >= 1 && body[s-1].Text == "!"
	b := s // the index where the operand, its ! included, starts
	if neg {
		b = s - 1
	}
	andBefore := b >= 2 && body[b-1].Text == "&" && body[b-2].Text == "&"
	andAfter := k+2 < len(body) && body[k+1].Text == "&" && body[k+2].Text == "&"
	switch {
	case neg && (andBefore || andAfter):
		return "rising-edge"
	case !neg && s >= 2 && body[s-1].Text == "=" && body[s-2].Text == "!", !neg && k+2 < len(body) && body[k+1].Text == "!" && body[k+2].Text == "=":
		return "edge"
	case !neg && andAfter && k+4 < len(body) && body[k+3].Text == "!" && body[k+4].Text != "=":
		return "falling-edge"
	case !neg && andBefore && negatedOperand(body, b-3):
		return "falling-edge"
	}
	return ""
}

// negatedOperand: the operand that ends at body[end] starts with a ! (`!x && F`, `!getIn().getValue() && F`).
func negatedOperand(body []javasrc.Token, end int) bool {
	j := end
	for j >= 0 {
		switch t := body[j]; {
		case t.Text == ")" || t.Text == "]":
			open, close := "(", ")"
			if t.Text == "]" {
				open, close = "[", "]"
			}
			for depth := 0; j >= 0; j-- {
				if body[j].Text == close {
					depth++
				} else if body[j].Text == open {
					if depth--; depth == 0 {
						break
					}
				}
			}
			j--
		case t.Kind == javasrc.TokIdent:
			j--
			if j >= 0 && body[j].Text == "." {
				j--
			} else {
				return j >= 0 && body[j].Text == "!"
			}
		default:
			return false
		}
	}
	return false
}

// waiver: the line above the field (fieldLine) or above the edge test (edgeLine), 0-based, is a // comment line that
// carries a marker with a reason.
func waiver(f *javasrc.File, fieldLine, edgeLine int) (string, bool) {
	for _, at := range []int{fieldLine, edgeLine} {
		i := at - 1
		if i < 0 {
			continue
		}
		above := strings.TrimSpace(f.Raw[i])
		if !strings.HasPrefix(above, "//") || strings.TrimSpace(f.Stripped()[i]) != "" {
			continue
		}
		if m := marker.FindStringSubmatch(above); m != nil {
			return strings.TrimSpace(m[1]), true
		}
	}
	return "", false
}
