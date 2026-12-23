package triageconsole

import (
	"fmt"
	"os"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// readConsole is the text of the console f, ok false when it cannot be triaged (the message is printed).
func readConsole(f string, s cli.Stdio) (content string, ok bool) {
	b, err := os.ReadFile(f)
	if err != nil { // the bash failed open here (awk's fatal open skipped every row)
		fmt.Fprintf(s.Err, "triage-console: cannot read %s: %s\n", f, strerror.Text(err))
		return "", false
	}
	content = string(b)
	switch {
	case content == "":
		fmt.Fprintf(s.Err, "triage-console: %s is empty\n", f)
	case strings.IndexByte(content, 0) >= 0 && !hasRecord(content):
		fmt.Fprintf(s.Err, "triage-console: cannot read %s: it is a binary file (a NUL byte and no console record)\n", f)
		return "", false
	}
	return content, true
}

// hasRecord reports whether content holds a console header: a log with a stray NUL does, a binary file does not.
func hasRecord(content string) bool {
	for line := range strings.SplitSeq(content, "\n") {
		if level, next := levelField(line); isLevel(level) && strings.HasPrefix(next, "[") {
			return true
		}
	}
	return false
}
