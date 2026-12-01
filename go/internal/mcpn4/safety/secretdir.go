package safety

import (
	"fmt"
	"os"
	"syscall"

	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// CheckSecretDir is the check of --secret-dir, made at start and again at every read of a secret
// file, the state directory's trust rule: the directory exists (it is never created: the operator
// puts the files there), is a directory (Lstat: not a symbolic link to one) the current user owns,
// and is not group- or world-writable. Nothing is ever chmodded.
func CheckSecretDir(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return &Error{fmt.Sprintf("--secret-dir %s cannot be inspected (%s)", path, strerror.Text(err))}
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return &Error{fmt.Sprintf("--secret-dir %s is a symbolic link: name the directory itself", path)}
	}
	if !info.IsDir() {
		return &Error{fmt.Sprintf("--secret-dir %s is not a directory", path)}
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Getuid() {
		return &Error{fmt.Sprintf("--secret-dir %s is owned by another user: choose a directory you own "+
			"(the server never changes its permissions)", path)}
	}
	if info.Mode().Perm()&0o022 != 0 {
		return &Error{fmt.Sprintf("--secret-dir %s is group/world-writable (mode %o): run `chmod 700 %s` "+
			"yourself or choose another directory (the server never changes permissions)", path, imode(info), path)}
	}
	return nil
}
