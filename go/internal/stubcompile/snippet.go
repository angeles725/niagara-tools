package stubcompile

import (
	"crypto/sha1"
	"encoding/hex"
	"regexp"
	"strings"
)

// Snippet is one fenced java block of a guide. Fences tagged `java-pseudo` (or `java pseudo`), and blocks whose
// first line is `// pseudo`, are sketches, not code: they are counted, never compiled.
type Snippet struct {
	File string // repository-relative path of the guide
	Line int    // line of the opening fence
	Text string
	Hash string // of the text: a baseline entry follows the content, not the line number
}

// ID is the baseline identity of the snippet.
func (s Snippet) ID() string { return "snippet:" + s.File + ":" + s.Hash }

var pseudoRE = regexp.MustCompile(`^//\s*pseudo\b`)

// Extract returns the java fences of a guide that are to be compiled and the number of pseudo fences skipped.
func Extract(rel, md string) (out []Snippet, pseudo int) {
	lines := strings.Split(md, "\n")
	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimLeft(lines[i], " \t")
		if !strings.HasPrefix(trimmed, "```") {
			continue
		}
		indent := len(lines[i]) - len(trimmed)
		info := strings.Fields(strings.TrimLeft(trimmed, "`"))
		var body []string
		j := i + 1
		for ; j < len(lines) && strings.TrimSpace(lines[j]) != "```"; j++ {
			body = append(body, dedent(lines[j], indent))
		}
		if len(info) > 0 && info[0] == "java-pseudo" {
			pseudo++
		} else if len(info) > 0 && info[0] == "java" {
			text := strings.Trim(strings.Join(body, "\n"), "\n")
			if isPseudo(info[1:], text) {
				pseudo++
			} else if strings.TrimSpace(text) != "" {
				out = append(out, Snippet{File: rel, Line: i + 1, Text: text, Hash: hash(text)})
			}
		}
		i = j
	}
	return out, pseudo
}

func isPseudo(info []string, text string) bool {
	for _, w := range info {
		if w == "pseudo" || w == "//pseudo" {
			return true
		}
	}
	for _, l := range strings.Split(text, "\n") {
		if strings.TrimSpace(l) != "" {
			return pseudoRE.MatchString(strings.TrimSpace(l))
		}
	}
	return false
}

func dedent(l string, n int) string {
	for i := 0; i < n && len(l) > 0 && (l[0] == ' ' || l[0] == '\t'); i++ {
		l = l[1:]
	}
	return l
}

func hash(text string) string {
	var norm []string
	for _, l := range strings.Split(text, "\n") {
		norm = append(norm, strings.TrimRight(l, " \t\r"))
	}
	sum := sha1.Sum([]byte(strings.Join(norm, "\n")))
	return hex.EncodeToString(sum[:])[:8]
}
