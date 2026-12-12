package buildmodule

import "strings"

// argFile is the text of a javac @argfile that names the paths, one per line. javac splits an argfile at white space
// and reads a # as the start of a comment, so a path that holds either (or a quote or a backslash) is written in double
// quotes with its backslashes and quotes escaped; any other path is written as it is.
func argFile(paths []string) string {
	var b strings.Builder
	for _, p := range paths {
		if strings.ContainsAny(p, " \t\"'\\#") {
			p = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(p) + `"`
		}
		b.WriteString(p + "\n")
	}
	return b.String()
}
