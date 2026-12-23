package templatedrift

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"syscall"
)

// unread is the sources that exist and could not be read. Any makes the run incomplete: a root is never called
// current, and a folder never empty, over code nobody read.
type unread struct {
	seen map[string]bool
	list []source
}

type source struct{ path, cause string }

// add records err for path, once. A path that is not there was not given, so it is no unread source.
func (u *unread) add(path string, err error) {
	if err == nil || errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) || u.seen[path] {
		return
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	if u.seen == nil {
		u.seen = map[string]bool{}
	}
	u.seen[path] = true
	text := err.Error()
	if text != "" && text[0] >= 'a' && text[0] <= 'z' {
		text = string(text[0]-'a'+'A') + text[1:]
	}
	u.list = append(u.list, source{path, text})
}

// report writes one line per source since the first from of them; quiet names the cause and no path.
func (u *unread) report(w io.Writer, from int, quiet bool) {
	for _, s := range u.list[from:] {
		if quiet {
			fmt.Fprintf(w, "template-drift: cannot read a source: %s (run without --summary to name it)\n", s.cause)
			continue
		}
		fmt.Fprintf(w, "template-drift: cannot read %s: %s\n", s.path, s.cause)
	}
}
