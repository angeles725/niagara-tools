// Command n4-report compares saved station evidence offline.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/n4report"
)

func main() {
	cli.Run(n4report.Main)
}
