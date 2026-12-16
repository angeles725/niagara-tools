// Command card-reflow wraps a guide card from stdin to stdout.
package main

import (
	"os"

	"github.com/angeles725/niagara-tools/go/internal/cardwidth"
	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func main() {
	cli.Run(func(args []string, s cli.Stdio) int {
		return cardwidth.ReflowMain(args, s, os.Stdin)
	})
}
