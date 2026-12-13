package puretest

// flagScratch names the directory the run makes its own temporary subdirectory in (#1493). The default is
// $TMPDIR (os.TempDir), never a path of the tool's own: a runner a caller scripts passes its dir through.
const flagScratch = "--scratch"

// takeScratch removes --scratch <dir> from args, wherever it stands, and sets r.scratch. ok is false when the
// option has no value or is given twice or empty.
func (r *run) takeScratch(args []string) (rest []string, ok bool) {
	seen := false
	for i := 0; i < len(args); i++ {
		if args[i] != flagScratch {
			rest = append(rest, args[i])
			continue
		}
		if seen || i+1 >= len(args) || args[i+1] == "" {
			return nil, false
		}
		seen, r.scratch = true, args[i+1]
		i++
	}
	return rest, true
}
