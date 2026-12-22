package indexed

import (
	"errors"
	"io/fs"
	"syscall"

	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// Cannot records a source of the module that exists and could not be read, as "<path>: <cause>". A path that is
// not there, and a file that is read and is not well-formed, are not recorded.
func (o *Own) Cannot(path string, err error) {
	var pe *fs.PathError
	if errors.As(err, &pe) && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
		o.Unread = append(o.Unread, path+": "+strerror.Text(pe.Err))
	}
}
