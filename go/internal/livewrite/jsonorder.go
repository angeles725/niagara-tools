package livewrite

import (
	"encoding/json"
	"sort"
)

// rank orders the types as jq sorts them (null, false, true, numbers, strings, arrays, objects).
func rank(v any) int {
	switch x := v.(type) {
	case nil:
		return 0
	case bool:
		if x {
			return 2
		}
		return 1
	case json.Number:
		return 3
	case string:
		return 4
	case []any:
		return 5
	}
	return 6
}

func less(a, b any) bool {
	if ra, rb := rank(a), rank(b); ra != rb {
		return ra < rb
	}
	switch x := a.(type) {
	case json.Number:
		fa, _ := num(x)
		fb, _ := num(b)
		return fa < fb
	case string:
		return x < b.(string)
	}
	return line(a) < line(b)
}

// sorted is a copy of vs in jq order.
func sorted(vs []any) []any {
	out := append([]any(nil), vs...)
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

// groups are the runs of equal values of vs in jq order (jq's group_by(.)).
func groups(vs []any) [][]any {
	var out [][]any
	for _, v := range sorted(vs) {
		if n := len(out); n > 0 && line(out[n-1][0]) == line(v) {
			out[n-1] = append(out[n-1], v)
		} else {
			out = append(out, []any{v})
		}
	}
	return out
}

// member is jq's `array | index(v) != null` for a scalar v.
func member(vs []any, v any) bool {
	for _, x := range vs {
		if line(x) == line(v) {
			return true
		}
	}
	return false
}
