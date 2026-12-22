package shellsubsterrexit

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/shsrc"
)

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

// hazard: the substitution's own commands hold a pipeline (| or |&) or a command word that is a function the script
// defines. A command word starts the substitution or follows an operator, a newline, a word as `!` or an assignment.
func hazard(toks []shsrc.Token, funcs map[string]bool) bool {
	cmd := true
	for _, t := range toks {
		switch {
		case t.Kind != shsrc.Word:
			if t.Text == "|" || t.Text == "|&" {
				return true
			}
			cmd = true
		case !cmd || shsrc.Leads(t.Text) || strings.Contains(t.Text, "=") && !strings.HasPrefix(t.Text, "="):
		case funcs[t.Text]:
			return true
		default:
			cmd = false
		}
	}
	return false
}
