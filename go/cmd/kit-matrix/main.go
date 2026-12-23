// Command kit-matrix generates build-n4-module-kit/matrices/*.md from their JSON data and looks up the CVE rows
// of a Niagara version (`kit-matrix --help`).
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/kitmatrix"
)

func main() { cli.Run(kitmatrix.Main) }
