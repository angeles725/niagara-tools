package rcscan

import (
	"regexp"
	"strings"
)

var (
	jsString = regexp.MustCompile("'(?:[^'\\\\]|\\\\.)*'|\"(?:[^\"\\\\]|\\\\.)*\"|`[^`]*`")
	lineCmt  = regexp.MustCompile(`//.*$`)
	thenCall = regexp.MustCompile(`\.[[:space:]]*then[[:space:]]*\(`)
	fnSeg    = regexp.MustCompile(`(function([^A-Za-z0-9_$][^{}]*)?|=>[[:space:]]*)$`)
	// funcDecl: `function name(`, or `name = function`, `name: function`, `name = (…) =>` and `name = x =>`
	// (with an optional const/let/var and async). Group 1 or 2 is the name.
	funcDecl = regexp.MustCompile(`function[[:space:]]+([A-Za-z_$][A-Za-z0-9_$]*)[[:space:]]*\(|` +
		`([A-Za-z_$][A-Za-z0-9_$]*)[[:space:]]*[:=][[:space:]]*(?:async[[:space:]]+)?` +
		`(?:function([^A-Za-z0-9_$]|$)|\([^)]*\)[[:space:]]*=>|[A-Za-z_$][A-Za-z0-9_$]*[[:space:]]*=>)`)
)

// frame is one open brace of promiseFuncs: its function name ("" for an anonymous one or a block), whether it
// is a function body, and whether a promise signal was met directly in it.
type frame struct {
	name    string
	fn, hit bool
}

// promiseFuncs names the functions of one JavaScript file whose body starts a promise chain: a `.then(` or a
// fetch( call in the body itself or in a block of it (a nested function is judged on its own). Names come from
// `function name(`, `name = function`, `name: function` and `name = (...) =>`; an arrow with an expression body
// counts when its line has the signal. String literals and comments are not read.
func promiseFuncs(lines []string) map[string]bool {
	out := map[string]bool{}
	var st []frame
	pending := ""
	for _, raw := range lines {
		if commentOnly.MatchString(raw) {
			continue
		}
		ln := lineCmt.ReplaceAllString(jsString.ReplaceAllString(raw, `""`), "")
		sig := map[int]bool{}
		for _, m := range thenCall.FindAllStringIndex(ln, -1) {
			sig[m[0]] = true
		}
		for _, m := range fetchCall.lr.FindAllStringIndex(ln, -1) {
			sig[m[0]] = true
		}
		decls := funcDecl.FindAllStringSubmatchIndex(ln, -1)
		seg := 0
		for i := 0; i < len(ln); i++ {
			for len(decls) > 0 && decls[0][0] <= i {
				d := decls[0]
				decls = decls[1:]
				name := ln[max(d[2], d[4]):max(d[3], d[5])]
				if strings.Contains(ln[d[0]:d[1]], "=>") && !strings.HasPrefix(strings.TrimSpace(ln[d[1]:]), "{") &&
					strings.TrimSpace(ln[d[1]:]) != "" { // an expression body
					for p := range sig {
						out[name] = out[name] || p >= d[1]
					}
					continue
				}
				pending = name
			}
			switch {
			case sig[i]:
				for j := len(st) - 1; j >= 0; j-- {
					st[j].hit = true
					if st[j].fn {
						break
					}
				}
			case ln[i] == '{':
				f := frame{name: pending, fn: pending != "" || fnSeg.MatchString(ln[seg:i])}
				st, pending, seg = append(st, f), "", i+1
			case ln[i] == '}' && len(st) > 0:
				if f := st[len(st)-1]; f.name != "" && f.hit {
					out[f.name] = true
				}
				st, seg = st[:len(st)-1], i+1
			case ln[i] == ';':
				seg = i + 1
			}
		}
	}
	return out
}
