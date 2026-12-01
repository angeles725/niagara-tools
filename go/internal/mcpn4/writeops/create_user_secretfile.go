package writeops

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/safety"
)

// maxPasswordFile bounds a secret file.
const maxPasswordFile = 4096

// readFilePassword is a file inside the secret directory, checked again at every read: the
// directory (a directory the server's user owns that is not a symbolic link and not group- or
// world-writable), then the file (a plain name, not a symlink, a regular file the user owns that
// group and others cannot touch, with no other hard link, of at most 4096 bytes). It is opened
// without following a link and without blocking, and read only when what was opened is the
// regular file that was checked. One trailing "\r\n" or "\n" is removed, nothing else.
func readFilePassword(pol plan.Secrets, name string) ([]byte, error) {
	shown := pyjson.StrRepr(name)
	if pol.Dir == "" {
		return nil, plan.ToolError(msgPwNoDir)
	}
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") || filepath.Base(name) != name {
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileName, shown))
	}
	if err := safety.CheckSecretDir(pol.Dir); err != nil {
		return nil, plan.ToolError(fmt.Sprintf(msgPwDirNow, shown, plan.PyStr(err)))
	}
	path := filepath.Join(pol.Dir, name)
	info, err := os.Lstat(path)
	if err != nil {
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileRead, shown, "not found or not readable"))
	}
	if err := checkSecretFile(shown, info); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileRead, shown, "not readable"))
	}
	defer f.Close()
	now, err := f.Stat()
	if err != nil || !os.SameFile(info, now) {
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileRead, shown, "it changed while it was opened"))
	}
	if err := checkSecretFile(shown, now); err != nil { // what was opened, not what was named
		return nil, err
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxPasswordFile+1))
	if err != nil {
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileRead, shown, "not readable"))
	}
	if len(raw) > maxPasswordFile {
		wipe(raw)
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileLong, shown))
	}
	if bytes.HasSuffix(raw, []byte("\r\n")) {
		raw = raw[:len(raw)-2]
	} else if bytes.HasSuffix(raw, []byte("\n")) {
		raw = raw[:len(raw)-1]
	}
	return raw, nil
}

// checkSecretFile refuses a secret file that is not a regular file, is loose, or has another name.
func checkSecretFile(shown string, info os.FileInfo) error {
	if kind := notRegular(info); kind != "" {
		return plan.ToolError(fmt.Sprintf(msgPwFileKind, shown, kind))
	}
	if why := safety.LooseFileReason(info); why != "" {
		return plan.ToolError(fmt.Sprintf(msgPwFileLoose, shown, why))
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Nlink > 1 {
		return plan.ToolError(fmt.Sprintf(msgPwFileLinks, shown))
	}
	return nil
}

// notRegular says what a directory entry is when it is not a regular file, "" when it is one.
func notRegular(info os.FileInfo) string {
	switch mode := info.Mode(); {
	case mode&os.ModeSymlink != 0:
		return "a symbolic link"
	case mode.IsDir():
		return "a directory"
	case !mode.IsRegular():
		return "a special file"
	}
	return ""
}
