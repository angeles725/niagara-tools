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
	setFieldUsage = "usage: kit-state.sh set-field [--apply] <module-root> niagara_target|plugin_version|api_inventory <value>\n" +
		"Dry run by default. --apply silently updates one field in the module's BUILD-STATE.md.\n" +
		"Use 2 to 4 dotted numbers for versions, or unknown for any field.\n" +
		"For api_inventory, quote the summary after 'api_inventory:' from api-inventory.sh --state-line.\n"
	invalidState    = "kit-state: set-field requires one valid, non-generated module envelope in BUILD-STATE.md"
	unreadableState = "kit-state: set-field cannot read a regular module BUILD-STATE.md"
)

// setField is deliberately separate from the generators: no default root,
// no --write path, and no output other than the requested field and values.
func setField(args []string, s cli.Stdio) int {
	if len(args) == 2 && args[0] == "set-field" && args[1] == "--help" {
		return writePreview(s, setFieldUsage)
	}
	if len(args) == 0 || args[0] != "set-field" {
		fmt.Fprint(s.Err, setFieldUsage)
		return gen.ExitUsage
	}
	args = args[1:]
	apply := len(args) > 0 && args[0] == "--apply"
	if apply {
		args = args[1:]
	}
	if len(args) != 3 || args[0] == "" || strings.HasPrefix(args[0], "-") ||
		!buildstatefields.ValidPreviewValue(args[1], args[2]) {
		fmt.Fprint(s.Err, setFieldUsage)
		return gen.ExitUsage
	}
	// Joining first would collapse link/.. before the filesystem follows link.
	root, err := filepath.EvalSymlinks(args[0])
	if err != nil {
		fmt.Fprintln(s.Err, unreadableState)
		return gen.ExitEnv
	}
	field, value := args[1], args[2]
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
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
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
	if apply {
		if !applyField(path, info, text, field, old, value) {
			fmt.Fprintln(s.Err, "kit-state: set-field cannot update module BUILD-STATE.md")
			return gen.ExitEnv
		}
		return gen.ExitOK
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
