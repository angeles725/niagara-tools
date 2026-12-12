// Command dist-manifest-report reads the manifest and the entry list of a backup .dist without extracting it
// (issue #1305). Run it through build-n4-module-kit/toolbelt/dist-manifest-report.sh, which builds this binary on demand.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/distmanifest"
)

func main() { cli.Run(distmanifest.Main) }
