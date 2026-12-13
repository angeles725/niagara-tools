package bajascriptcalls

import "github.com/angeles725/niagara-tools/go/internal/jssrc"

// entries lists the [key, value-from, value-to) of each property of the object literal at a[0]: the key of a name or string
// key, and the token range of its value up to the next comma at the literal's own level.
func (s *scan) entries(a [2]int) [][3]int {
	var out [][3]int
	end := s.match[a[0]]
	for j := a[0] + 1; j < end && j < len(s.toks); {
		key := j
		if !s.is(j+1, ":") || (s.toks[j].Kind != jssrc.Ident && s.toks[j].Kind != jssrc.String) {
			j = s.skipTo(j, end)
			continue
		}
		to := s.skipTo(j+2, end)
		out = append(out, [3]int{key, j + 2, to})
		j = to
	}
	return out
}

// skipTo is the index after the next comma at the level of from, or end.
func (s *scan) skipTo(from, end int) int {
	for j := from; j < end; j++ {
		if m := s.match[j]; m > j && s.toks[j].Kind == jssrc.Punct {
			j = m
		} else if s.is(j, ",") {
			return j + 1
		}
	}
	return end
}

// hasKey: the object literal has a property named one of names.
func (s *scan) hasKey(a [2]int, names ...string) bool {
	for _, e := range s.entries(a) {
		for _, n := range names {
			if s.toks[e[0]].Text == n {
				return true
			}
		}
	}
	return false
}

// literalValue is "number" or "string" when the object literal has a slot key and a value key whose value is a number or a
// string literal (a leading minus allowed), "" otherwise.
func (s *scan) literalValue(a [2]int) string {
	slot, kind := false, ""
	for _, e := range s.entries(a) {
		switch s.toks[e[0]].Text {
		case "slot":
			slot = true
		case "value":
			v := s.toks[e[1]:e[2]]
			if len(v) > 0 && v[0].Text == "-" {
				v = v[1:]
			}
			if len(v) > 0 && v[len(v)-1].Text == "," {
				v = v[:len(v)-1]
			}
			if len(v) == 1 && v[0].Kind == jssrc.Number {
				kind = "number"
			} else if len(v) == 1 && v[0].Kind == jssrc.String {
				kind = "string"
			}
		}
	}
	if slot {
		return kind
	}
	return ""
}
