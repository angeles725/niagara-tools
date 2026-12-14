package livewrite

import "fmt"

// checkErrors are the problems of links, checks, races, watch and ignore_keys, after those of the points.
func checkErrors(spec any, pnames []any) (out []string) {
	add := func(format string, a ...any) { out = append(out, fmt.Sprintf(format, a...)) }
	links, checks, races := list(orDefault(get(spec, "links"), []any{})), list(orDefault(get(spec, "checks"), []any{})),
		list(orDefault(get(spec, "races"), []any{}))
	if l := get(spec, "links"); typeName(l) != "array" || len(list(l)) == 0 || len(list(l)) > 50 {
		add("links must hold 1 to 50 entries")
	}
	for _, l := range links {
		if typeName(l) != "object" || !isName(get(l, "from")) || !isSlot(get(l, "to")) || !isName(get(l, "to_slot")) ||
			(has(l, "from_slot") && !isName(get(l, "from_slot"))) {
			add("link needs from (a point name), to (a slot path) and to_slot (a slot name)")
		}
	}
	for _, l := range links {
		if typeName(l) == "object" && !member(pnames, get(l, "from")) {
			add("link from %s: not a point of this spec", show(get(l, "from")))
		}
	}
	if len(checks)+len(races) == 0 {
		add("the spec has no checks and no races")
	}
	out = append(out, checkRows(checks)...)
	out = append(out, raceRows(races)...)
	var names []any
	for _, c := range append(append([]any{}, checks...), races...) {
		names = append(names, get(c, "name"))
	}
	for _, g := range groups(names) {
		if len(g) > 1 {
			add("name %s is used twice among checks and races", show(g[0]))
		}
	}
	for _, w := range list(orDefault(get(spec, "watch"), []any{})) {
		if !isSlot(w) {
			add("watch entries are slot paths")
		}
	}
	for _, k := range list(orDefault(get(spec, "ignore_keys"), []any{})) {
		if _, ok := isString(k); !ok {
			add("ignore_keys are strings")
		}
	}
	return out
}

func badName(c any) bool {
	n, ok := isString(get(c, "name"))
	return typeName(c) != "object" || !ok || n == ""
}

func checkRows(checks []any) (out []string) {
	add := func(format string, a ...any) { out = append(out, fmt.Sprintf(format, a...)) }
	for _, c := range checks {
		if badName(c) {
			add("every check needs a name")
		}
	}
	for _, c := range checks {
		if typeName(c) == "object" {
			out = append(out, reqErrs(c, "check "+show(orDefault(get(c, "name"), "?")))...)
		}
	}
	for _, c := range checks {
		if typeName(c) != "object" {
			continue
		}
		if !statusOK(get(c, "expect_status")) {
			add("check %s: expect_status must be a status or a non-empty list of statuses", show(get(c, "name")))
		}
	}
	for _, c := range checks {
		if typeName(c) != "object" {
			continue
		}
		_, jqStr := isString(get(c, "expect_jq"))
		_, contStr := isString(get(c, "expect_contains"))
		_, authBool := get(c, "auth").(bool)
		if (has(c, "expect_jq") && !jqStr) || (has(c, "expect_contains") && !contStr) || (has(c, "auth") && !authBool) {
			add("check %s: expect_jq and expect_contains are strings, auth a boolean", show(get(c, "name")))
		}
	}
	return out
}

// statusOK is a status, or a non-empty list of statuses.
func statusOK(v any) bool {
	if a, ok := v.([]any); ok {
		if len(a) == 0 {
			return false
		}
		for _, s := range a {
			if !isStatus(s) {
				return false
			}
		}
		return true
	}
	return isStatus(v)
}

func raceRows(races []any) (out []string) {
	add := func(format string, a ...any) { out = append(out, fmt.Sprintf(format, a...)) }
	for _, r := range races {
		if badName(r) {
			add("every race needs a name")
		}
	}
	for _, r := range races {
		if typeName(r) == "object" && (typeName(get(r, "requests")) != "array" || len(list(get(r, "requests"))) < 2) {
			add("race %s: needs 2 or more requests", show(get(r, "name")))
		}
	}
	for _, r := range races {
		if typeName(r) == "object" && typeName(get(r, "requests")) == "array" {
			for _, rq := range list(get(r, "requests")) {
				out = append(out, reqErrs(rq, "race "+show(orDefault(get(r, "name"), "?")))...)
			}
		}
	}
	for _, r := range races {
		if typeName(r) != "object" || typeName(get(r, "requests")) != "array" {
			continue
		}
		es := get(r, "expect_statuses")
		bad := typeName(es) != "array" || len(list(es)) != len(list(get(r, "requests")))
		for _, s := range list(es) {
			bad = bad || !isStatus(s)
		}
		if bad {
			add("race %s: expect_statuses needs one status per request", show(get(r, "name")))
		}
	}
	return out
}
