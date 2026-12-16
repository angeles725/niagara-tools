package kitstate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/buildstate"
	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/gen"
)

const (
	setFieldUsage = "usage: kit-state.sh set-field <module-root> niagara_target|plugin_version <value>\n" +
		"Dry run only: preview one field in the module's BUILD-STATE.md. Use 2 to 4 dotted numbers or unknown.\n"
	invalidState    = "kit-state: set-field requires one valid, non-generated module envelope in BUILD-STATE.md"
	unreadableState = "kit-state: set-field cannot read a regular module BUILD-STATE.md"
)

// setField is deliberately separate from the generators: no default root,
// no --write path, and no output other than the requested field and values.
func setField(args []string, s cli.Stdio) int {
	if len(args) == 2 && args[0] == "set-field" && args[1] == "--help" {
		return writePreview(s, setFieldUsage)
	}
	if len(args) != 4 || args[0] != "set-field" || args[1] == "" || strings.HasPrefix(args[1], "-") ||
		(args[2] != buildstatefields.TargetField && args[2] != buildstatefields.PluginField) ||
		(args[3] != buildstatefields.SignerUnknown && !buildstatefields.ValidVersion(args[3])) {
		fmt.Fprint(s.Err, setFieldUsage)
		return gen.ExitUsage
	}
	// Joining first would collapse link/.. before the filesystem follows link.
	root, err := filepath.EvalSymlinks(args[1])
	if err != nil {
		fmt.Fprintln(s.Err, unreadableState)
		return gen.ExitEnv
	}
	field, value := args[2], args[3]
	for _, name := range []string{buildstate.SourceName, "ledger.d"} {
		if _, err := os.Lstat(filepath.Join(root, name)); err == nil {
			fmt.Fprintln(s.Err, invalidState)
			return gen.ExitStale
		} else if !os.IsNotExist(err) {
			fmt.Fprintln(s.Err, unreadableState)
			return gen.ExitEnv
		}
	}
	path := filepath.Join(root, buildstate.OutputName)
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		fmt.Fprintln(s.Err, unreadableState)
		return gen.ExitEnv
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(s.Err, unreadableState)
		return gen.ExitEnv
	}
	text := string(data)
	old, ok := buildstatefields.PreviewTargetValue(text, field)
	if !ok || strings.Contains(text, "<!-- GENERATED") {
		fmt.Fprintln(s.Err, invalidState)
		return gen.ExitStale
	}
	if old == "" {
		old = "(absent)"
	}
	return writePreview(s, fmt.Sprintf("dry run: %s: %s -> %s\n", field, old, value))
}

func writePreview(s cli.Stdio, text string) int {
	if _, err := fmt.Fprint(s.Out, text); err != nil {
		fmt.Fprintln(s.Err, "kit-state: set-field cannot write output")
		return gen.ExitEnv
	}
	return gen.ExitOK
}
