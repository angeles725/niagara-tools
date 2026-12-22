package silentprotection

import (
	"sort"
	"strings"
)

// joinSorted is `sort -u | tr '\n' ' '` in the C locale: the unique names in byte order, each followed
// by one space.
func joinSorted(names []string) string {
	sort.Strings(names)
	var b strings.Builder
	for i, n := range names {
		if i > 0 && n == names[i-1] {
			continue
		}
		b.WriteString(n)
		b.WriteByte(' ')
	}
	return b.String()
}

// awkSplit is awk's split(s, a, " "): the fields between runs of blanks.
func awkSplit(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(space, r) })
}

// inList is the bash in_list(): word between single spaces in " " list " ".
func inList(word, list string) bool { return strings.Contains(" "+list+" ", " "+word+" ") }

// cap1 is toupper(substr(s,1,1)) substr(s,2) in the C locale.
func cap1(s string) string {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return s
	}
	return string(s[0]-'a'+'A') + s[1:]
}

// cutAt is awk's sub(/[<chars>].*/, "", s): s up to its first byte in chars.
func cutAt(s, chars string) string {
	if i := strings.IndexAny(s, chars); i >= 0 {
		return s[:i]
	}
	return s
}

// stripBlanks is awk's gsub(/[[:space:]]/, "", s).
func stripBlanks(s string) string {
	if !strings.ContainsAny(s, space) {
		return s
	}
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if strings.IndexByte(space, s[i]) < 0 {
			b = append(b, s[i])
		}
	}
	return string(b)
}

// cutComment is awk's sub(/\/\/.*$/, "", s): s up to its first "//".
func cutComment(s string) string {
	if i := strings.Index(s, "//"); i >= 0 {
		return s[:i]
	}
	return s
}

// subFirst is awk's sub(re, "", s): the first match removed.
func subFirst(re interface{ FindStringIndex(string) []int }, s string) string {
	if loc := re.FindStringIndex(s); loc != nil {
		return s[:loc[0]] + s[loc[1]:]
	}
	return s
}
