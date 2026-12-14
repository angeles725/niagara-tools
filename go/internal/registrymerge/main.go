package registrymerge

import (
	"fmt"
	"os"

	"github.com/angeles725/niagara-tools/go/internal/atomicfile"
	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const usage = "usage: registry-merge BASE OURS THEIRS [PATH]   (git: %O %A %B %P; the result replaces OURS)\n"

// Main is `registry-merge BASE OURS THEIRS [PATH]`, the arguments git passes a merge driver. Exit 0:
// merged, the result replaces OURS. Exit 1: refused, OURS is left as it was so git keeps the conflict.
// Exit 2: usage or an unreadable or unwritable file.
func Main(args []string, s cli.Stdio) int {
	if len(args) < 3 || len(args) > 4 {
		fmt.Fprint(s.Err, usage)
		return 2
	}
	var in [3][]byte
	for i := range in {
		data, err := os.ReadFile(args[i])
		if err != nil {
			fmt.Fprintf(s.Err, "registry-merge: %v\n", err)
			return 2
		}
		in[i] = data
	}
	path := "registry.json"
	if len(args) == 4 {
		path = args[3]
	}
	merged, err := Merge(in[0], in[1], in[2])
	if err != nil {
		fmt.Fprintf(s.Err, "registry-merge: %s: %v\n", path, err)
		return 1
	}
	if err := atomicfile.Write(args[1], merged); err != nil {
		fmt.Fprintf(s.Err, "registry-merge: %v\n", err)
		return 2
	}
	return 0
}
