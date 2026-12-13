package stationpull

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/winpath"
)

// NativePath is p as the local path the plat executable understands. plat.exe (run under WSL) is a
// Windows program: /mnt/c/a/b becomes C:\a\b (winpath.ToWindows), and a path outside a /mnt/<drive> mount is an
// error because plat.exe cannot write there. Any other plat gets p unchanged.
func NativePath(p, exe string) (string, error) {
	if !strings.HasSuffix(strings.ToLower(exe), ".exe") {
		return p, nil
	}
	win, err := winpath.ToWindows(p)
	if err != nil {
		return "", fmt.Errorf("%s is not under /mnt/<drive>: plat.exe can only write to a Windows drive", p)
	}
	return win, nil
}
