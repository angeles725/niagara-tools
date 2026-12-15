package n4kit

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func help(args []string, s cli.Stdio) int {
	if len(args) == 0 {
		fmt.Fprint(s.Out, overview())
		return 0
	}
	v, ok := findVerb(args[0])
	if !ok {
		return unknown(args[0], s)
	}
	fmt.Fprint(s.Out, verbHelp(v))
	return 0
}

func overview() string {
	var b strings.Builder
	b.WriteString(usage + "\nVerbs (each runs an existing tool; arguments pass through, its exit code is kept):\n")
	for _, v := range verbs {
		fmt.Fprintf(&b, "  %-10s %s\n", v.name, v.summary)
	}
	b.WriteString("  help       n4kit help [verb]\n")
	b.WriteString("  exit-codes print the one exit-code table (--markdown: the source of EXIT-CODES.md)\n")
	b.WriteString("  completion n4kit completion bash\n")
	b.WriteString("\nn4kit <verb> --help shows the tool's own help. --shared-exit maps the tool's exit code to\n")
	b.WriteString("the shared table (n4kit exit-codes); without it the tool's code is returned unchanged.\n")
	return b.String()
}

func verbHelp(v verb) string {
	var b strings.Builder
	fmt.Fprintf(&b, "n4kit %s [args...] — %s\n", v.name, v.summary)
	switch {
	case len(v.candidates) == 0:
		fmt.Fprintf(&b, "Not yet available (%s): exit %d.\n", v.issue, ExitUnavailable)
	case v.issue != "":
		fmt.Fprintf(&b, "Runs %s when it exists (%s); otherwise: not yet available, exit %d.\n",
			strings.Join(v.candidates, " or "), v.issue, ExitUnavailable)
	default:
		fmt.Fprintf(&b, "Runs %s with the arguments unchanged and returns its exit code.\n", v.candidates[0])
		fmt.Fprintf(&b, "The tool's own help: n4kit %s --help\n", v.name)
	}
	return b.String()
}

func exitCodes(args []string, s cli.Stdio) int {
	switch {
	case len(args) == 0:
		fmt.Fprint(s.Out, Text())
	case len(args) == 1 && args[0] == "--markdown":
		fmt.Fprint(s.Out, Markdown())
	default:
		fmt.Fprintln(s.Err, "usage: n4kit exit-codes [--markdown]")
		return 2
	}
	return 0
}
