// Package winpath is the one place the kit converts between a Windows drive path (C:\Niagara\modules,
// C:/Niagara/modules) and the WSL path of the same file (/mnt/c/Niagara/modules). A Niagara install, a station
// modules directory or a plat.exe destination is always a Windows path: each tool used to convert (or refuse)
// that form by itself (#1498). Spaces are kept as they are; a UNC path (\\host\share) is refused, as no tool of
// the kit can use one.
package winpath

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

// Mount is WSL's automount root: drive C: is Mount + "/c". A test of a tool that converts paths points it at a
// temporary directory; the *At functions take another root for one call.
var Mount = "/mnt"

// ErrUNC is the refusal of a path that names a network share.
var ErrUNC = errors.New(`a UNC path (\\host\share) cannot be used: mount the share on a drive letter`)

// letter reports whether b is a drive letter.
func letter(b byte) bool { return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' }

// IsDrive reports whether p is a drive path: a letter, a colon and then the end or a separator (C:, C:\x, C:/x).
// C:x (relative to the drive's current directory) is not.
func IsDrive(p string) bool {
	return len(p) >= 2 && letter(p[0]) && p[1] == ':' && (len(p) == 2 || p[2] == '\\' || p[2] == '/')
}

// ToWSL is p as a WSL path under Mount; see ToWSLAt.
func ToWSL(p string) (string, bool, error) { return ToWSLAt(Mount, p) }

// ToWSLAt reads a drive path (C:\a\b or C:/a/b) as mount/c/a/b. changed is false, and p comes back as it is,
// for any other value (a WSL path, a relative path, an empty one). A UNC path is ErrUNC, p unchanged.
func ToWSLAt(mount, p string) (out string, changed bool, err error) {
	if strings.HasPrefix(p, `\\`) {
		return p, false, ErrUNC
	}
	if !IsDrive(p) {
		return p, false, nil
	}
	return mount + "/" + strings.ToLower(p[:1]) + strings.ReplaceAll(p[2:], `\`, "/"), true, nil
}

// ToWindows is a WSL path under Mount (/mnt/c/a/b) as its drive path (C:\a\b); see ToWindowsAt.
func ToWindows(p string) (string, error) { return ToWindowsAt(Mount, p) }

// ToWindowsAt maps mount/c/a/b to C:\a\b, and mount/c to C:\. The path is cleaned first (a/../b is read as b); a
// path that is not under mount/<letter> is an error, as no drive holds it.
func ToWindowsAt(mount, p string) (string, error) {
	if p != "" {
		if rel, ok := strings.CutPrefix(path.Clean(p), path.Clean(mount)+"/"); ok {
			drive, rest, _ := strings.Cut(rel, "/")
			if len(drive) == 1 && letter(drive[0]) {
				return strings.ToUpper(drive) + `:\` + strings.ReplaceAll(rest, "/", `\`), nil
			}
		}
	}
	return "", fmt.Errorf("%s is not under %s/<drive>", p, mount)
}
