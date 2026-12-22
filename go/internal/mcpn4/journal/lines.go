package journal

import (
	"bytes"
	"os"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// line is one line of lines: its 1-based number and its JSON object, nil when it is unreadable
// (then reason says why, and torn holds the text of a cut record).
type line struct {
	n            int
	entry        *pyjson.Object
	reason, torn string
}

// isTorn is whether an undecodable line is what is left of a record of ours: one of the writer's
// objects cut short, or the zero bytes a crash leaves. Other junk is skipped, as Python skips it.
func isTorn(raw []byte) bool {
	return string(raw) == "{" || bytes.HasPrefix(raw, []byte(`{"`)) || bytes.IndexByte(raw, 0) >= 0
}

// lines is _JsonlFile._lines: the file split as bytes.splitlines splits it (LF, CRLF and CR,
// the line ends readlines() honours) and decoded line by line, so one bad byte costs one line,
// not the file (issues #448, #466). A missing file is empty; a torn line is unreadable (#1781).
func (f File) lines() []line {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return nil
	}
	return splitLines(data)
}

func splitLines(data []byte) []line {
	var out []line
	for n := 1; len(data) > 0; n++ {
		raw, end := data, len(data)
		if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
			raw, end = data[:i], i+1
			if data[i] == '\r' && i+1 < len(data) && data[i+1] == '\n' {
				end++
			}
		}
		data = data[end:]
		if !utf8.Valid(raw) { // strict UTF-8, as bytes.decode("utf-8") (surrogates refused)
			out = append(out, line{n: n, reason: "UnicodeDecodeError"})
			continue
		}
		v, err := loads(raw)
		o, _ := v.(*pyjson.Object)
		switch {
		case changed(raw, o):
			out = append(out, line{n: n, reason: reasonChanged})
		case o != nil:
			out = append(out, line{n: n, entry: unsealed(o)})
		case err != nil && isTorn(raw):
			out = append(out, line{n: n, reason: "JSONDecodeError", torn: string(raw)})
		}
	}
	return out
}
