package launchergen

import (
	"errors"
	"strings"
)

const stanza = `here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf '@name@: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" @binary@)" || exit 3
exec "$BIN"@args@ "$@"
`

// Body is the generated text of a launcher: `set -u` to the final exec, ending in a newline.
func Body(r Row) string {
	args := ""
	if r.Args != "" {
		args = " " + r.Args
	}
	return strings.NewReplacer("@name@", r.Name, "@binary@", r.Binary, "@args@", args).Replace(
		"set -u\n" + leads[r.Lead] + stanza)
}

// ErrNoHeader and ErrNoBody mark a launcher the generator cannot rewrite: it must open with a `#` header and have a
// non-comment line to start the body at.
var (
	ErrNoHeader = errors.New("it has no # header before its first code line")
	ErrNoBody   = errors.New("it has only a # header and no code line")
)

// Rewrite returns src with its body replaced by Body(r); the header, every byte before the first line that is neither
// a `#` comment nor blank, is kept as it is.
func Rewrite(src string, r Row) (string, error) {
	end := headerEnd(src)
	switch {
	case end == 0:
		return "", ErrNoHeader
	case end == len(src):
		return "", ErrNoBody
	}
	return src[:end] + Body(r), nil
}

// headerEnd is the offset of the first line that is not a `#` comment or blank (len(src) when there is none).
func headerEnd(src string) int {
	for pos := 0; pos < len(src); {
		line, next := src[pos:], len(src)
		if nl := strings.IndexByte(line, '\n'); nl >= 0 {
			line, next = line[:nl], pos+nl+1
		}
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#") {
			return pos
		}
		pos = next
	}
	return len(src)
}
