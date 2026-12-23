package scaffoldmodule

// moduleType is one --type: the bundled fixture it copies and the link-in slots of the fixture's
// component, which the station-test overlay tests ("" = the type gets no overlay); ownLogin says the type also
// gets the login overlay (the dashboard: the -rt part carries the station's login page). kind is the `type:` line
// the fixture's MODULE-MAP.md declares for a module that is not a component module ("" = none); the structure
// lint exempts such a module from a rule only when its map declares the kind (types/structure.md § Module map).
type moduleType struct {
	name        string
	fixture     string
	linkInSlots string
	kind        string
	ownLogin    bool   // the module ships its own login (templates/dashboard-login, overlay in login.go)
	overlay     string // templates/<overlay> laid over the fixture copy ("" = none; typeoverlay.go)
	docSuffix   string // the registered name of the type its help page documents is <Module><docSuffix> (doc.go)
	noDoc       bool   // the module registers no component type, so --with-doc has no page to name
	sample      string // the sample --with-sample may ask for ("" = the type has none)
	// sampleOverlay is the templates/<overlay> that replaces overlay when the sample is asked for (sample.go).
	sampleOverlay string
	offload       bool // the fixture carries the opt-in async-offload component --with-offload emits (offload.go)
}

// moduleTypes is the --type table. The driver fixture ships its own loopback station test, so it has no
// overlay (types/driver-authoring.md § 12.1). The library fixture holds no Java, so templates/library adds one pure
// class and its test (a jar with no class fails verify-module). The
// service starts from the library fixture (a bare -rt part): templates/service replaces its plumbing and adds the
// minimal service and one pure class; --with-sample export lays templates/service-job (the export job) instead
// (types/service.md). The background worker starts from it the same way:
// templates/background-worker replaces the plumbing and adds a BWorker over a bounded queue
// (types/background-worker.md).
// The third-party type also starts from it: templates/library-module
// replaces its plumbing with a wrapper part that embeds one library (uberjar, licence files) and adds a consumer part
// (types/third-party-libraries.md).
// The wb type starts from it as well: templates/wb-field-editor replaces the plumbing and adds an -rt part (a struct,
// the component that holds it, the pure rule) and a -wb part (the field editor registered on the struct, rung 1 of
// types/wb-widgets.md).
var moduleTypes = []moduleType{
	{name: "logic", fixture: "MinimalPan", linkInSlots: `"setpoint", "interval"`, offload: true},
	{name: "dashboard", fixture: "MinimalDash", linkInSlots: `"setpoint", "status"`, ownLogin: true},
	{name: "driver", fixture: "MinimalDriver", docSuffix: "Network"},
	{name: "library", fixture: "MinimalLibrary", kind: "library", overlay: "library", noDoc: true},
	{name: "service", fixture: "MinimalLibrary", overlay: "service", docSuffix: "Service",
		sample: "export", sampleOverlay: "service-job"},
	{name: "rpc-endpoint", fixture: "MinimalLibrary", overlay: "rpc-endpoint/files", docSuffix: "Endpoint"},
	{name: "servlet-data", fixture: "MinimalLibrary", overlay: "servlet-data/files", docSuffix: "DataServlet"},
	{name: "bajascript-data", fixture: "MinimalLibrary", overlay: "bajascript-data/files", docSuffix: "DataPanel"},
	{name: "background-worker", fixture: "MinimalLibrary", overlay: "background-worker", docSuffix: "Worker"},
	{name: "history-chart", fixture: "MinimalLibrary", kind: "library", overlay: "history-chart", noDoc: true},
	{name: "third-party", fixture: "MinimalLibrary", kind: "library", overlay: "library-module", noDoc: true},
	{name: "wb", fixture: "MinimalLibrary", overlay: "wb-field-editor", docSuffix: "Band"},
}

// Option names. --vendor, --target-version and --plugin-version are written into the emitted tree
// (checkValues gates them); --type only selects a fixture.
const (
	optVendor        = "--vendor"
	optTargetVersion = "--target-version"
	optPluginVersion = "--plugin-version"
	optType          = "--type"
	optWithDoc       = "--with-doc"     // a flag: no value
	optWithOffload   = "--with-offload" // a flag: no value
	optWithSample    = "--with-sample"
)

// Option defaults. --vendor has none: the scaffold never guesses the module's identity.
const (
	defaultType          = "logic"
	defaultTargetVersion = "4.14"
	defaultPluginVersion = "7.6.17"
)

// pluginForTarget is the Niagara gradle plugin a release ships in <niagara_home>/etc/m2, the default
// --plugin-version for that --target-version (read from 4.13.2, 4.14 and 4.15 installations); a release not
// listed keeps defaultPluginVersion.
var pluginForTarget = map[string]string{"4.13": "7.3.40", "4.14": "7.6.17", "4.15": "7.6.22"}

// What the fixtures are written with; a run replaces each by the module's value.
const (
	fixtureVendor        = "Example"
	fixtureVendorLower   = "angeles"
	fixtureTargetVersion = "4.14"
	fixturePluginVersion = "7.6.17"
)

// Tokens of templates/station-test (types/moduleTest.md).
const (
	templateModule      = "ModuleA"
	templateVendor      = "Example"
	templatePackage     = "com.example."
	templatePackagePath = "com/example/"
	templateLinkInSlots = "@LINK_IN_SLOTS@"
)

// Tokens of templates/dashboard-login: the lower-case module name (the dashboard path, the asset prefix) and the
// palette namespace prefix, besides the station-test ones above.
const (
	templateModuleLower = "modulea"
	templateSym         = "@SYM@"
)

// Kit paths below <toolbelt>/.. and emitted paths below the destination.
const (
	stationTestDir     = "templates/station-test"
	stationTestProbe   = "moduleTest-include.xml" // the file whose presence says the template is bundled
	loginDir           = "templates/dashboard-login"
	loginProbe         = "fragments/module-include.xml" // the file whose presence says the template is bundled
	overlayProbe       = "MODULE-MAP.md"                // the file whose presence says templates/<overlay> is bundled
	serviceJobProbe    = "MODULE-MAP.md"                // the file whose presence says a type overlay template is bundled
	docDir             = "templates/doc"
	docProbe           = "fragments/module-map-row.txt" // the file whose presence says templates/doc is bundled
	loginFragmentDir   = "fragments"
	ledgerTemplatePath = "templates/VERSION-LEDGER.md"
	ledgerDest         = "odd/VERSION-LEDGER.md"
	ledgerSampleRow    = "| <Module> | <x.y.z> |" // a line starting with this is the template's sample row
	rootWrapperScript  = "gradlew"                // emitted executable
)

func lookupType(name string) (moduleType, bool) {
	for _, t := range moduleTypes {
		if t.name == name {
			return t, true
		}
	}
	return moduleType{}, false
}
