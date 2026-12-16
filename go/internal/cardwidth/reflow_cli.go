package cardwidth

import (
	"fmt"
	"io"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// ReflowMain runs the stdin-to-stdout card-reflow command.
func ReflowMain(args []string, s cli.Stdio, in io.Reader) int {
	const usage = "usage: card-reflow < card.md > wrapped.md\nWrap guide prose at %d characters; review the result before replacing the card.\n"
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintf(s.Out, usage, Limit)
		return 0
	}
	if len(args) != 0 {
		fmt.Fprintf(s.Err, usage, Limit)
		return 2
	}
	data, err := io.ReadAll(in)
	if err == nil {
		_, err = io.WriteString(s.Out, reflow(string(data)))
	}
	if err != nil {
		fmt.Fprintln(s.Err, "card-reflow:", err)
		return 3
	}
	return 0
}
