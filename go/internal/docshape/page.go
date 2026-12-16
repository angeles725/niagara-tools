package docshape

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Scan start/end tags in ordinary generated HTML. Consume quoted attributes and
// comments as units, and skip raw text through its closing tag. This is a layout
// check for the help processor, not validation or HTML error recovery.
var tag = regexp.MustCompile(`(?is)<!--.*?-->|<(/?[a-z][a-z0-9:._-]*)(?:\s(?:[^<>"']|"[^"]*"|'[^']*')*)?/?>`)
var rawEnd = map[string]*regexp.Regexp{
	"script":   regexp.MustCompile(`(?i)</script\s*>`),
	"style":    regexp.MustCompile(`(?i)</style\s*>`),
	"textarea": regexp.MustCompile(`(?i)</textarea\s*>`),
	"title":    regexp.MustCompile(`(?i)</title\s*>`),
}

func checkPage(name string, data []byte, out io.Writer) {
	if !utf8.Valid(data) {
		fmt.Fprintf(out, "FAIL  %s: invalid UTF-8\n", name)
		return
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	seen := make(map[string]bool)
	line, cursor := 1, 0
	for pos := 0; pos < len(data); {
		m := tag.FindSubmatchIndex(data[pos:])
		if m == nil {
			break
		}
		i, next := pos+m[0], pos+m[1]
		if m[2] < 0 {
			pos = next
			continue
		}
		key := strings.ToLower(string(data[pos+m[2] : pos+m[3]]))
		pos = next
		if end := rawEnd[key]; end != nil {
			close := end.FindIndex(data[pos:])
			if close == nil {
				break
			}
			pos += close[1]
			continue
		}
		switch key {
		case "head", "body", "/body":
			seen[key] = true
			// Include the preceding tag in this span. Without a newline two
			// consecutive layout tags cannot both be first on their line.
			span := data[cursor:i]
			line += bytes.Count(span, []byte{'\n'})
			cursor = i
			if len(bytes.TrimSpace(span[bytes.LastIndexByte(span, '\n')+1:])) != 0 {
				fmt.Fprintf(out, "WARN  %s:%d: start <%s> on a new line\n", name, line, key)
			}
		}
	}
	for _, key := range []string{"head", "body", "/body"} {
		if !seen[key] {
			fmt.Fprintf(out, "WARN  %s: missing <%s>\n", name, key)
		}
	}
}
