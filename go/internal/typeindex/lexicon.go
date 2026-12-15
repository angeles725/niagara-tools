package typeindex

import (
	"sort"
	"strings"
)

// LexiconKeys are the key names of a Java .properties lexicon file, in file order: a "#" or "!" line is a comment, a
// line ends in a continuation when it has an odd run of trailing backslashes, and the key ends at the first
// unescaped "=", ":" or blank. The values are never kept (the index holds names only, never Tridium text).
func LexiconKeys(data []byte) []string {
	var keys []string
	cont := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		wasCont := cont
		if cont = (len(line)-len(strings.TrimRight(line, `\`)))%2 == 1; wasCont {
			continue
		}
		line = strings.TrimLeft(line, " \t\f")
		if line == "" || line[0] == '#' || line[0] == '!' {
			cont = false
			continue
		}
		var key strings.Builder
		for i := 0; i < len(line); i++ {
			c := line[i]
			if c == '\\' && i+1 < len(line) {
				i++
				key.WriteByte(line[i])
			} else if c == '=' || c == ':' || c == ' ' || c == '\t' || c == '\f' {
				break
			} else {
				key.WriteByte(c)
			}
		}
		if key.Len() > 0 {
			keys = append(keys, key.String())
		}
	}
	return keys
}

// HasLexicons says whether the index holds lexicon keys at all; an index built before they were recorded does not,
// and a lint then says so instead of judging every key absent.
func (x *Index) HasLexicons() bool { return len(x.Lexicon) > 0 }

// HasKey says whether module's root lexicon has the key.
func (x *Index) HasKey(module, key string) bool {
	keys := x.Lexicon[module]
	i := sort.SearchStrings(keys, key)
	return i < len(keys) && keys[i] == key
}

// jarLexicon is the root lexicon of a module jar: <module.xml name>.lexicon (control-rt.lexicon), else module.lexicon.
// A language lexicon jar names other modules' files, so it yields nothing.
func jarLexicon(jar string, m moduleXML) ([]string, error) {
	for _, name := range []string{m.Name + ".lexicon", "module.lexicon"} {
		data, ok, err := jarEntry(jar, name)
		if err != nil || ok {
			return LexiconKeys(data), err
		}
	}
	return nil, nil
}

// sortKeys sorts and de-duplicates every module's keys, and returns how many remain.
func sortKeys(lex map[string][]string) (n int) {
	for mod, keys := range lex {
		sort.Strings(keys)
		out := keys[:0]
		for i, k := range keys {
			if i == 0 || k != keys[i-1] {
				out = append(out, k)
			}
		}
		lex[mod] = out
		n += len(out)
	}
	return n
}
