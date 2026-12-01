package writeops

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/safety"
)

// pwSource is where a call's password comes from: the name of an environment variable of the
// server process or of a file in the operator's secret directory. The caller never passes the
// password itself.
type pwSource struct{ kind, name string } // kind is "env" or "file"

func (s pwSource) label() string { return s.kind + " " + s.name }

// maxPasswordFile bounds a secret file.
const maxPasswordFile = 4096

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// readPassword reads the password from its source under the operator's policy and returns it as
// bytes (the caller clears them). A refusal never holds the password.
func readPassword(pol plan.Secrets, src pwSource) ([]byte, error) {
	if pol.Getenv == nil {
		pol.Getenv = func(string) string { return "" }
	}
	var pw []byte
	var err error
	if src.kind == "env" {
		pw, err = readEnvPassword(pol, src.name)
	} else {
		pw, err = readFilePassword(pol, src.name)
	}
	if err != nil {
		return nil, err
	}
	if len(pw) == 0 {
		return nil, plan.ToolError(msgPwEmpty)
	}
	if !utf8.Valid(pw) {
		wipe(pw)
		return nil, plan.ToolError(msgPwUTF8)
	}
	if strings.IndexByte(string(pw), 0) >= 0 {
		wipe(pw)
		return nil, plan.ToolError(msgPwNUL)
	}
	if own := pol.Getenv(pol.CredentialEnv + "_PASSWORD"); own != "" && own == string(pw) {
		wipe(pw)
		return nil, plan.ToolError(msgPwSame)
	}
	return pw, nil
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// readEnvPassword is the variable name, which must start with an operator prefix and not be a
// session credential variable (else the tool would be an oracle on any secret of the process).
func readEnvPassword(pol plan.Secrets, name string) ([]byte, error) {
	shown := pyjson.StrRepr(name)
	if !envName.MatchString(name) {
		return nil, plan.ToolError(fmt.Sprintf(msgPwEnvName, shown))
	}
	allowed := false
	for _, p := range pol.EnvPrefixes {
		allowed = allowed || strings.HasPrefix(name, p)
	}
	if !allowed {
		return nil, plan.ToolError(fmt.Sprintf(msgPwEnvPrefix, shown))
	}
	if name == pol.CredentialEnv+"_USER" || name == pol.CredentialEnv+"_PASSWORD" {
		return nil, plan.ToolError(fmt.Sprintf(msgPwEnvCred, shown))
	}
	value := pol.Getenv(name)
	if value == "" {
		return nil, plan.ToolError(fmt.Sprintf(msgPwEnvUnset, shown))
	}
	return []byte(value), nil
}

// readFilePassword is a file inside the secret directory: a plain name (no path), not a symlink,
// a regular file the server's user owns that group and others cannot touch (mode 0600 or tighter),
// of at most 4096 bytes; one trailing newline is removed.
func readFilePassword(pol plan.Secrets, name string) ([]byte, error) {
	shown := pyjson.StrRepr(name)
	if pol.Dir == "" {
		return nil, plan.ToolError(msgPwNoDir)
	}
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") || filepath.Base(name) != name {
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileName, shown))
	}
	path := filepath.Join(pol.Dir, name)
	info, err := os.Lstat(path)
	if err != nil {
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileRead, shown, "not found or not readable"))
	}
	if kind := notRegular(info); kind != "" {
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileKind, shown, kind))
	}
	if why := safety.LooseFileReason(info); why != "" {
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileLoose, shown, why))
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileRead, shown, "not readable"))
	}
	defer f.Close()
	if now, err := f.Stat(); err != nil || !os.SameFile(info, now) {
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileRead, shown, "it changed while it was opened"))
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxPasswordFile+1))
	if err != nil {
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileRead, shown, "not readable"))
	}
	if len(raw) > maxPasswordFile {
		wipe(raw)
		return nil, plan.ToolError(fmt.Sprintf(msgPwFileLong, shown))
	}
	if n := len(raw); n > 0 && raw[n-1] == '\n' {
		raw = raw[:n-1]
	}
	return raw, nil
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
