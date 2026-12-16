// Command widget-serial-resolve checks a browser source tree without running JavaScript.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/widgetserial"
)

func main() { cli.Run(widgetserial.Main) }
