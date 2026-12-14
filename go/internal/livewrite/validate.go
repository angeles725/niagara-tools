package livewrite

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	nameRe  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)
	slotRe  = regexp.MustCompile(`^/[^|:]*$`)
	typeRe  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*:[A-Za-z][A-Za-z0-9]*$`)
	methods = []any{"GET", "POST", "PUT", "DELETE", "PATCH"}
)

func isString(v any) (string, bool) { s, ok := v.(string); return s, ok }

func isName(v any) bool { s, ok := isString(v); return ok && nameRe.MatchString(s) }

func isSlot(v any) bool {
	s, ok := isString(v)
	return ok && slotRe.MatchString(s) && !strings.Contains(s, "//")
}

func isMethod(v any) bool { s, ok := isString(v); return ok && member(methods, s) }

func isType(v any) bool { s, ok := isString(orDefault(v, "")); return ok && typeRe.MatchString(s) }

// reqErrs are the problems of one request object (a check, or a request of a race); w names it.
func reqErrs(r any, w string) (out []string) {
	if !isMethod(get(r, "method")) {
		out = append(out, w+": method must be GET, POST, PUT, DELETE or PATCH")
	}
	if p, ok := isString(get(r, "path")); !ok || len(p) == 0 || p[0] != '/' {
		out = append(out, w+": path must start with /")
	}
	if has(r, "headers") {
		h, isObj := get(r, "headers").(map[string]any)
		bad := !isObj
		for _, v := range h {
			if _, ok := isString(v); !ok {
				bad = true
			}
		}
		if bad {
			out = append(out, w+": headers must be an object of strings")
		}
	}
	if has(r, "body") {
		if t := typeName(get(r, "body")); t != "object" && t != "array" && t != "string" {
			out = append(out, w+": body must be an object, an array or a string")
		}
	}
	return out
}

// specErrors lists every problem of the spec, in the order the shell script's jq program found them; none is a spec
// that may run.
func specErrors(spec any) []string {
	pts := list(orDefault(get(spec, "points"), []any{}))
	var pnames, linked []any
	for _, p := range pts {
		pnames = append(pnames, get(p, "name"))
	}
	for _, l := range list(orDefault(get(spec, "links"), []any{})) {
		linked = append(linked, get(l, "from"))
	}
	var out []string
	add := func(format string, a ...any) { out = append(out, fmt.Sprintf(format, a...)) }
	if sc := get(spec, "scratch"); typeName(sc) != "object" || !isSlot(get(sc, "parent")) || !isName(get(sc, "name")) {
		add("scratch must be {parent: a slot path, name: a slot name}")
	}
	if ab := get(spec, "api_base"); has(spec, "api_base") {
		if s, ok := isString(ab); !ok || (s != "" && s[0] != '/') {
			add(`api_base must be "" or start with /`)
		}
	}
	if p := get(spec, "points"); typeName(p) != "array" || len(list(p)) == 0 {
		add("points must be a non-empty array")
	}
	out = append(out, pointErrors(pts, pnames, linked)...)
	return append(out, checkErrors(spec, pnames)...)
}

func pointErrors(pts, pnames, linked []any) (out []string) {
	add := func(format string, a ...any) { out = append(out, fmt.Sprintf(format, a...)) }
	for _, p := range pts {
		if !isName(get(p, "name")) || !isType(get(p, "type")) {
			add("point %s: needs a name and a type module:Type", show(orDefault(get(p, "name"), "?")))
		}
	}
	for _, g := range groups(pnames) {
		if len(g) > 1 {
			add("point %s: listed twice", show(g[0]))
		}
	}
	for _, p := range pts {
		for _, s := range list(orDefault(get(p, "set"), []any{})) {
			if !isName(orDefault(get(s, "slot"), "")) || get(s, "value") == nil || !isType(get(s, "value_type")) {
				add("point %s: each set needs slot, value and value_type module:Type", show(get(p, "name")))
			}
		}
	}
	for _, p := range pts {
		if n := get(p, "name"); isName(n) && !member(linked, n) {
			add("point %s: no link starts at it, so no check can reach it (an unlinked slot reads unlinked)", show(n))
		}
	}
	for _, p := range pts {
		for _, partner := range list(orDefault(get(p, "requires_partners"), []any{})) {
			if !member(pnames, partner) || !member(linked, partner) {
				add("point %s: needs partner %s, which the fixture does not make and link; the module would refuse the write limits-unknown",
					show(get(p, "name")), show(partner))
			}
		}
	}
	return out
}
