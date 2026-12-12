package readtools

// n4_security_policy (#1193): the slots read and their type defaults, from the Niagara 4.14.0.162
// classes (niagara-research block 1471 §1471.4); none was read from a live station.

// Kinds of a policy slot's value.
const (
	kindBool = "bool"
	kindInt  = "int"
	kindMs   = "ms" // a baja:RelTime, encoded as its millisecond count
)

// policySlot is one slot read: its path under the component, kind and type default (a bool is
// "true"/"false", the others a whole number).
type policySlot struct {
	path, kind string
	def        int64
	defBool    bool
}

// userServiceSlots are the BUserService slots (BUserService.java:150-169): lock-out and the
// default auto-logoff period.
var userServiceSlots = []policySlot{
	{path: "lockOutEnabled", kind: kindBool, defBool: true},
	{path: "lockOutPeriod", kind: kindMs, def: 10000},
	{path: "maxBadLoginsBeforeLockOut", kind: kindInt, def: 5},
	{path: "lockOutWindow", kind: kindMs, def: 30000},
	{path: "defaultAutoLogoffPeriod", kind: kindMs, def: 15 * 60 * 1000},
}

// passwordConfigSlots are the BGlobalPasswordConfiguration slots (BGlobalPasswordConfiguration.java:51-59)
// and its BPasswordStrength fields (BPasswordStrength.java:81-86), the latter under passwordStrength.
var passwordConfigSlots = []policySlot{
	{path: "passwordStrength/minimumLength", kind: kindInt, def: 10},
	{path: "passwordStrength/maximumLength", kind: kindInt, def: 64},
	{path: "passwordStrength/minimumLowerCase", kind: kindInt, def: 1},
	{path: "passwordStrength/minimumUpperCase", kind: kindInt, def: 1},
	{path: "passwordStrength/minimumDigits", kind: kindInt, def: 1},
	{path: "passwordStrength/minimumSpecial", kind: kindInt, def: 0},
	{path: "expirationInterval", kind: kindMs, def: 365 * 24 * 3600 * 1000},
	{path: "warningPeriod", kind: kindMs, def: 30 * 24 * 3600 * 1000},
	{path: "passwordHistoryLength", kind: kindInt, def: 2},
	{path: "minPasswordChangeInterval", kind: kindMs, def: 24 * 3600 * 1000},
}

// The ORDs read.
const (
	authSchemesOrd     = "station:|slot:/Services/AuthenticationService/authenticationSchemes"
	schemeConfigSlot   = "globalPasswordConfiguration"
	policyBasisNoRead  = "%s could not be read (%s): its settings are unknown"
	policyNoSchemeConf = "has no globalPasswordConfiguration: its password policy is not read here"
	policyBadValue     = "%s of %s holds %s, which is not a %s: its value is null"
)
