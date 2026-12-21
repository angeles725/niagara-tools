package scaffoldmodule

import "strings"

// The --type list in the usage and in the unknown-type message is built from moduleTypes (types.go) when the
// package loads, so a new type row is the only edit a new type needs here.
var (
	// usageText is the usage block; the tool name in its lines is the launcher's.
	usageText = usageFor(typeNames())
	// unknownType takes the refused value as its one %s.
	unknownType = unknownTypeFor(typeNames())
)

// typeNames is the --type names of moduleTypes in table order.
func typeNames() []string {
	names := make([]string, len(moduleTypes))
	for i, t := range moduleTypes {
		names[i] = t.name
	}
	return names
}

// usageFor is the usage for the given --type names: "[--type <a|b|c>]".
func usageFor(names []string) string {
	return "usage: scaffold-module.sh <ModuleName> <out-dir> --vendor <v> [--target-version <x.y>] " +
		"[--plugin-version <x.y.z>] [--type <" + strings.Join(names, "|") + ">] [--with-doc] [--with-offload] [--with-sample export]\n" +
		"       scaffold-module.sh add-concern <Name> --root <module-root> [--part rt|ux|wb|se] [--adapter]\n"
}

// unknownTypeFor is the unknown --type message for the given names: "(must be a, b or c)" ("a" alone, "a or b"
// for two).
func unknownTypeFor(names []string) string {
	list := strings.Join(names, "")
	if n := len(names); n > 1 {
		list = strings.Join(names[:n-1], ", ") + " or " + names[n-1]
	}
	return "scaffold-module: unknown --type: %s (must be " + list + ")\n"
}

// Every other text scaffold-module prints.
const (
	unknownOption  = "scaffold-module: unknown option: %s\n"
	nameFirst      = "scaffold-module: ModuleName must start with an uppercase letter: %s\n"
	nameAlnum      = "scaffold-module: ModuleName must contain only alphanumeric characters: %s\n"
	vendorSegment  = "scaffold-module: --vendor must be one Java package segment once lowercased (an ASCII letter or _ first, then ASCII letters, digits or _): %s\n"
	vendorRequired = "scaffold-module: --vendor is required: the module's vendor, also its Java package segment once lowercased (e.g. --vendor Acme)\n"
	targetShape    = "scaffold-module: --target-version must be a Niagara release <major>.<minor>, digits only (e.g. 4.15): %s\n"
	pluginShape    = "scaffold-module: --plugin-version must be a plugin version <major>.<minor>.<patch>, digits only (e.g. 7.6.22): %s\n"

	toolbeltUnset      = "scaffold-module: " + ToolbeltEnv + " is unset (run through toolbelt/scaffold-module.sh)\n"
	fixtureMissing     = "scaffold-module: fixture skeleton not found: %s\n"
	outDirFault        = "scaffold-module: cannot create out-dir: %s\n"
	destExists         = "scaffold-module: destination already exists: %s\n"
	stationTestMissing = "scaffold-module: station-test template not found: %s\n"
	docNeedsType       = "scaffold-module: --with-doc needs a type that registers a component type; %s has none\n"
	offloadNeedsType   = "scaffold-module: --with-offload needs --type logic; %s has no async-offload component\n"
	sampleNeedsType    = "scaffold-module: --with-sample needs --type service; %s has no sample\n"
	unknownSample      = "scaffold-module: unknown --with-sample: %s (--type %s has: %s)\n"
	overlayMissing     = "scaffold-module: %s template not found: %s\n"
	docMissing         = "scaffold-module: doc template not found: %s\n"
	loginMissing       = "scaffold-module: dashboard-login template not found: %s\n"
	loginAnchor        = "scaffold-module: cannot add the %s to %s: %q not found\n"
	ledgerMissing      = "scaffold-module: version-ledger template not found: %s\n"
	writeFault         = "scaffold-module: %v\n"
	interruptedLine    = "scaffold-module: interrupted (%s)\n"
	partialRemoved     = "scaffold-module: removed the partial %s\n"
	partialStays       = "scaffold-module: could not remove the partial %s (%v): its files stay\n"
	cannotRun          = "scaffold-module: cannot run %s: %s\n"

	// emittedLines takes the ModuleName and the destination.
	emittedLines = "scaffold-module: emitted %s -> %s\n" +
		"scaffold-module: signing: set niagaraSigningAlias + niagaraSigningProfile (gradle properties) before the first build (a throwaway profile to copy: build-n4-module-kit/templates/signing-profile.xml)\n"
)
