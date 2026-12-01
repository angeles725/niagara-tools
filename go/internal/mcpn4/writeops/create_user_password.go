package writeops

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// pwSource is where a call's password comes from: the name of an environment variable of the
// server process or of a file in the operator's secret directory. The caller never passes the
// password itself.
type pwSource struct{ kind, name string } // kind is "env" or "file"

func (s pwSource) label() string { return s.kind + " " + s.name }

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
	if err := checkValue(pw); err != nil {
		wipe(pw)
		return nil, err
	}
	if own := pol.Getenv(pol.CredentialEnv + "_PASSWORD"); own != "" && own == string(pw) {
		wipe(pw)
		return nil, plan.ToolError(msgPwSame)
	}
	return pw, nil
}

// checkValue refuses a password that holds a NUL or a control character, is only whitespace, or has
// whitespace at either end (a stray newline or space of the file or the variable would be set as
// part of it). Its refusals are fixed texts: none quotes the value.
func checkValue(pw []byte) error {
	text := string(pw)
	if strings.IndexByte(text, 0) >= 0 {
		return plan.ToolError(msgPwNUL)
	}
	first, _ := utf8.DecodeRuneInString(text)
	last, _ := utf8.DecodeLastRuneInString(text)
	if strings.TrimFunc(text, unicode.IsSpace) == "" || unicode.IsSpace(first) || unicode.IsSpace(last) {
		return plan.ToolError(msgPwBlank)
	}
	if strings.IndexFunc(text, unicode.IsControl) >= 0 {
		return plan.ToolError(msgPwControl)
	}
	return nil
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
