package shellsubsterrexit

import "strings"

// errexit: the script turns errexit on with `set -e` (alone or in a bundle: -eu, -euo pipefail), `set -o errexit` or
// a shebang option (`#!/bin/bash -e`). A later `set +e` is not followed.
func errexit(raw, lines []string) bool {
	if len(raw) > 0 && shebangE.MatchString(raw[0]) {
		return true
	}
	for _, ln := range lines {
		w := strings.Fields(ln)
		if len(w) < 2 || w[0] != "set" {
			continue
		}
		for k, a := range w[1:] {
			if a == "--" {
				break
			}
			if optBundle.MatchString(a) || a == "-o" && k+2 < len(w) && w[k+2] == "errexit" {
				return true
			}
		}
	}
	return false
}

// inherited: the script sets `shopt -s inherit_errexit` on a line of code.
func inherited(lines []string) bool {
	for _, ln := range lines {
		if strings.Contains(ln, "inherit_errexit") && strings.Contains(ln, "shopt") && strings.Contains(ln, "-s") {
			return true
		}
	}
	return false
}

// functions is the set of function names the script defines (`name() {` and `function name`).
func functions(lines []string) map[string]bool {
	out := map[string]bool{}
	for _, ln := range lines {
		if m := funcDef.FindStringSubmatch(ln); m != nil {
			out[m[1]] = true
		} else if m := funcKw.FindStringSubmatch(ln); m != nil {
			out[m[1]] = true
		}
	}
	return out
}

// hazard: the substitution's own commands hold a pipeline (a single |, or |&) or a command word that is a function
// the script defines. A command word starts the body or follows a separator, ! or an assignment.
func hazard(body string, funcs map[string]bool) bool {
	cmd := true
	var word strings.Builder
	flush := func() bool {
		w := word.String()
		word.Reset()
		if w == "" {
			return false
		}
		if !cmd {
			return false
		}
		switch {
		case w == "!" || w == "{" || w == "time" || w == "then" || w == "do" || w == "else" || w == "if" || w == "while" || w == "until":
			return false // the command word is the next one
		case strings.Contains(w, "=") && !strings.HasPrefix(w, "="):
			return false // a leading assignment
		}
		cmd = false
		return funcs[w]
	}
	for i := 0; i < len(body); i++ {
		c := body[i]
		switch c {
		case ' ', '\t':
			if flush() {
				return true
			}
		case '\n', ';', '(', ')', '}':
			if flush() {
				return true
			}
			cmd = true
		case '|':
			if flush() {
				return true
			}
			if i+1 < len(body) && body[i+1] == '|' {
				i++
				cmd = true
				continue
			}
			return true
		case '&':
			if i > 0 && (body[i-1] == '>' || body[i-1] == '<') {
				word.WriteByte(c)
				continue
			}
			if flush() {
				return true
			}
			if i+1 < len(body) && body[i+1] == '&' {
				i++
			}
			cmd = true
		default:
			word.WriteByte(c)
		}
	}
	return flush()
}
