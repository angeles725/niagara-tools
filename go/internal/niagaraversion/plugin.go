package niagaraversion

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/pluginship"
)

// The Gradle plugin an installation ships (#1487): each install ships its own under <root>/etc/m2, so the
// version of build.sh --plugin-version is asked of the install, not read from a table.

// pluginRow prints the INFO row that names the plugin versions root ships; nothing when it ships none. It is
// information: it never changes an exit code.
func pluginRow(s cli.Stdio, root string) {
	if row := pluginship.Row(root, pluginship.Shipped(root+"/etc/m2")); row != "" {
		fmt.Fprintf(s.Out, "INFO  plugin-ships  %s\n", row)
	}
}

// pluginOnly is `check-target-version <installation>`: the plugin row of the installation, exit 0; an
// installation that cannot be read or ships no plugin is exit 2 and no row (nothing is guessed).
func pluginOnly(target string, s cli.Stdio) int {
	_, root, err := InstallVersion(target)
	if err != nil {
		fmt.Fprintf(s.Err, "check-target-version: %v\n", err)
		return ExitUsage
	}
	if pluginship.Row(root, pluginship.Shipped(root+"/etc/m2")) == "" {
		fmt.Fprintf(s.Err, "check-target-version: no Gradle plugin version under %s/etc/m2\n", root)
		return ExitUsage
	}
	pluginRow(s, root)
	return ExitOK
}
