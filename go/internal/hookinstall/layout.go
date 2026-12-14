// Package hookinstall is the Go side of scripts/install-hooks.sh (activate this repository's own
// .githooks) and scripts/install-client-hooks.sh (install the kit's pre-push gate into a client
// repository). The two script headers are the contracts.
//
// One file per concern: layout.go (names and paths, data), repohooks.go (install-hooks), hookcheck.go (its
// --check and --ensure modes), postmerge.go (the one hook it runs), clienthooks.go (install-client-hooks), activehooks.go (the default hooks
// directory scan). The git config read, the copy and the file tests come from internal/installtools.
package hookinstall

const (
	hooksDir      = ".githooks"      // the hooks directory both installers point core.hooksPath at
	hooksPathKey  = "core.hooksPath" // as written with `git config`
	hooksPathRead = "core.hookspath" // as `git config --list` spells it
	postMerge     = "./" + hooksDir + "/post-merge"

	// install-hooks also enables the merge driver .gitattributes names for registry.json.
	driverKey   = "merge.registry-json.driver"
	driverName  = "merge.registry-json.name"
	driverValue = "scripts/registry-merge.sh %O %A %B %P"
	driverLabel = "mcp-n4 registry merge by tool name"

	// install-client-hooks: paths under the kit checkout holding the launcher, and in the client clone.
	kitToolbelt   = "build-n4-module-kit/toolbelt"  // relative to the launcher's repository
	templateRel   = "/../templates/client-pre-push" // appended to the toolbelt path, as the script spelled it
	clientHook    = "/" + hooksDir + "/pre-push"    // appended to the client work tree root
	toolbeltKey   = "n4kit.toolbelt"                // local config: where the hook finds the kit
	sampleSuffix  = ".sample"                       // git's inactive example hooks
	clientIndent  = "                      "        // continuation lines of install-client-hooks
	installIndent = "              "                // continuation lines of install-hooks
)

// configItem is a git config key install-hooks writes besides core.hooksPath, with the value it writes.
type configItem struct{ key, value string }

// kitConfig is the one table of those keys: the installer writes it, --check compares against it and
// --ensure repairs from it, so a key added here is covered by all three.
var kitConfig = []configItem{{driverKey, driverValue}, {driverName, driverLabel}}
