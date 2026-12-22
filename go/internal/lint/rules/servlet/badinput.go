package servlet

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// rethrow is a throw statement in a catch body.
var rethrow = regexp.MustCompile(`(^|[^A-Za-z0-9_$])throw[[:space:]]`)

// parseFailure is the exceptions a parse call throws on bad input (NumberFormatException) and its supertypes.
var parseFailure = map[string]bool{"NumberFormatException": true, "IllegalArgumentException": true,
	"RuntimeException": true, "Exception": true, "Throwable": true}

// decidingCatches are the catch clauses that decide catch-no-400, each once, in try order: for every parse
// call (anyParse) in a try, the first clause catching its failure (parseFailure, a type's last name) on the
// innermost enclosing try that has one, the failure propagating outward past a try without one and past a
// clause that throws (it rethrows or replaces the failure, so an enclosing catch answers); when no enclosing
// try catches it, the first clause of the innermost enclosing try that has clauses, unless a clause threw it
// on. A parse in no try with a catch decides nothing (input-400 owns it).
func decidingCatches(t javasrc.Tries) []javasrc.Catch {
	type key struct{ try, clause int }
	chosen := map[key]bool{}
	for _, loc := range anyParse.FindAllStringIndex(t.Text, -1) {
		first, found, thrown := key{-1, 0}, false, false
		for i := len(t.List) - 1; i >= 0 && !found; i-- { // innermost first: a nested try comes after its outer one
			tr := t.List[i]
			if !(tr.At < loc[0] && loc[0] < tr.Body.Close) || len(tr.Catches) == 0 {
				continue
			}
			if first.try < 0 {
				first = key{i, 0}
			}
			for j, c := range tr.Catches {
				if !catches(c) {
					continue
				}
				if rethrow.MatchString(t.Text[c.Body.Open:min(c.Body.Close+1, len(t.Text))]) {
					thrown = true // the failure leaves this try: an enclosing catch answers it
				} else {
					chosen[key{i, j}], found = true, true
				}
				break
			}
		}
		if !found && !thrown && first.try >= 0 {
			chosen[first] = true
		}
	}
	var out []javasrc.Catch
	for i, tr := range t.List {
		for j, c := range tr.Catches {
			if chosen[key{i, j}] {
				out = append(out, c)
			}
		}
	}
	return out
}

// owner is the try statement clause c is attached to.
func owner(t javasrc.Tries, c javasrc.Catch) javasrc.Try {
	for _, tr := range t.List {
		for _, x := range tr.Catches {
			if x.At == c.At {
				return tr
			}
		}
	}
	return javasrc.Try{}
}

// catches reports whether clause c catches a parse failure.
func catches(c javasrc.Catch) bool {
	for _, ty := range c.Types {
		if parseFailure[ty[strings.LastIndexByte(ty, '.')+1:]] {
			return true
		}
	}
	return false
}

// inTry reports whether offset off (in t.Text) lies inside a try statement, its resource specification or its
// block (javasrc.TryBlocks), whose try keyword is in the same method or class-level lambda body as off
// (javasrc.Scopes, 1-based line): a try of another method, or one that closed before off, guards nothing; one
// that never closes (an unbalanced file) still counts. A line in no body has no try.
func inTry(t javasrc.Tries, scopes []javasrc.Method, line, off int) bool {
	m, ok := javasrc.Enclosing(scopes, line)
	if !ok {
		return false
	}
	start := t.Offset(m.Start)
	for _, tr := range t.List {
		if tr.At >= start && tr.At < off && off < tr.Body.Close {
			return true
		}
	}
	return false
}

// catchRows is catch-no-400: a catch that decides a parse failure and neither answers 400 nor reads again.
func catchRows(tries javasrc.Tries) []lint.Finding {
	var out []lint.Finding
	for _, c := range decidingCatches(tries) {
		if !badRequest.MatchString(tries.Text[c.Body.Open:min(c.Body.Close+1, len(tries.Text))]) &&
			!rereads(tries.Text, owner(tries, c), c) {
			out = append(out, lint.Finding{Check: "catch-no-400", Severity: lint.Unset, Line: tries.Line(c.At), Msg: msgCatch})
		}
	}
	return out
}

// inputRows is input-400: a parse call in no try of its method.
func inputRows(tries javasrc.Tries, scopes []javasrc.Method, lines []string) []lint.Finding {
	var out []lint.Finding
	for i, ln := range lines {
		if loc := parse.FindStringIndex(ln); loc != nil && !inTry(tries, scopes, i+1, tries.Offset(i+1)+loc[0]) {
			out = append(out, lint.Finding{Check: "input-400", Severity: lint.Fail, Line: i + 1, Msg: msgInput})
		}
	}
	return out
}
