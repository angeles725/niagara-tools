package typespec

import "regexp"

// lexRef is one lexicon key a file reads through a documented form, with its 1-based line.
type lexRef struct {
	module, key string
	line        int
	soft        bool // Lexicon.get: it returns null for an absent key, so a test for that is legitimate
}

// The documented ways a module reads a lexicon key with the module named in the same place (types/structure.md §
// Lexicon key catalogue, types/lexicon.md § 3): %lexicon(module:key)% in a facet, a format or a px; Lexicon.make("m",
// cx).getText("k"); the same through a variable bound by Lexicon.make("m") or LexiconModule.make("m"); and the
// exception and Localizable forms that take the module and the key as two literals. Lexicon.make(Type.class), a key
// or a module built at run time, and a call spread over several lines are not read.
var (
	mod       = `([A-Za-z][A-Za-z0-9_]*)`
	key       = `"([^"\\]+)"\s*[,)]` // a literal that a + continues is a built key, not read
	getter    = `\s*\.\s*(getText|getHtmlSafeText|get)\(\s*`
	mk        = `Lexicon(?:Module)?\.make\(\s*"` + mod + `"`
	lexPct    = regexp.MustCompile(`%lexicon\(\s*` + mod + `:([^()%\s]+)\)%`)
	lexChain  = regexp.MustCompile(mk + `[^;]*?\)` + getter + key)
	lexThrow  = regexp.MustCompile(`(?:Localizable(?:Runtime)?Exception\(|toLocalizable\()\s*"` + mod + `"\s*,\s*` + key)
	lexVarSet = regexp.MustCompile(`\b([A-Za-z_]\w*)\s*=\s*` + mk + `[^;()]*\)\s*;`)
	lexVarUse = regexp.MustCompile(`\b([A-Za-z_]\w*)` + getter + key)
)

// pctRefs are the %lexicon(module:key)% calls of one string or attribute value.
func pctRefs(text string, line int) (out []lexRef) {
	for _, m := range lexPct.FindAllStringSubmatch(text, -1) {
		out = append(out, lexRef{m[1], m[2], line, false})
	}
	return out
}

// javaRefs are the lexicon keys of the comment-free lines of a Java file.
func javaRefs(lines []string) (out []lexRef) {
	vars := map[string]string{}
	for _, l := range lines {
		for _, m := range lexVarSet.FindAllStringSubmatch(l, -1) {
			vars[m[1]] = m[2]
		}
	}
	for i, l := range lines {
		for _, m := range lexThrow.FindAllStringSubmatch(l, -1) {
			out = append(out, lexRef{m[1], m[2], i + 1, false})
		}
		for _, m := range lexChain.FindAllStringSubmatch(l, -1) {
			out = append(out, lexRef{m[1], m[3], i + 1, m[2] == "get"})
		}
		for _, m := range lexVarUse.FindAllStringSubmatch(l, -1) {
			if module, ok := vars[m[1]]; ok {
				out = append(out, lexRef{module, m[3], i + 1, m[2] == "get"})
			}
		}
		out = append(out, pctRefs(l, i+1)...)
	}
	return out
}
