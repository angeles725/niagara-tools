package readtools

// What the audit_trail section of n4_commissioning_report reads and says (#1198), as data. The section
// adds no query of its own: it runs the reads of n4_audit_trail_health (#1192), n4_users_audit and
// n4_security_policy (#1193). Every name they read comes from the Niagara 4.14.0.162 classes (niagara-research
// block 1471), none from a live station.

// The checks of the section, in reply order.
var (
	auditTrailChecks = []string{"audit_service_absent_or_disabled", "security_source_disabled", "trail_at_default_capacity"}
	auditUserChecks  = []string{"users_password_never_expires", "users_auto_logoff_off"}
	auditPolicyCheck = "policy_not_default"
)

// auditStrengthMinimums are the password strength slots whose value below the type default is a
// lowered strength, as the policy read keys them.
var auditStrengthMinimums = []string{"passwordStrength.minimumLength", "passwordStrength.minimumLowerCase",
	"passwordStrength.minimumUpperCase", "passwordStrength.minimumDigits"}

// auditUnverified are the type, history and slot names the section depends on that no live station has read.
var auditUnverified = []string{"history:AuditHistoryService", "history:SecurityAuditHistorySource", "AuditHistory",
	"SecurityHistory", "authenticator/passwordConfig/expiration", "autoLogoffSettings", "lockOutEnabled",
	"passwordStrength/minimumLength", "passwordStrength/minimumLowerCase", "passwordStrength/minimumUpperCase",
	"passwordStrength/minimumDigits", "authenticationSchemes", "globalPasswordConfiguration"}

// Messages of the audit_trail section.
const (
	auditUnverifiedNote = "These type, history and slot names come from the Niagara 4.14.0.162 classes and no live station has " +
		"read them yet: a station that names one differently shows as a type that answers no row (absent) or as a slot a load " +
		"omits (read at its type default). The section reports configuration and judges no rule."
	auditReadsNote = "The reads are those of n4_audit_trail_health, n4_users_audit and n4_security_policy, made once each; " +
		"the station requests they make are not counted in requests."
	auditPolicyNote = "Information, not findings: each value differs from the type default of the 4.14.0.162 classes as the " +
		"station answered it. Lock-out off and a lowered minimum are the station's choice."

	whyAuditTrail    = "the audit trail read failed"
	whyAuditUsers    = "the users read failed"
	whyAuditPolicy   = "the security policy read failed"
	whyAuditNoSource = "no audit source is present: there is no trail to size"
	whyAuditNoSvc    = "the AuditHistoryService is absent: the security source lives below it, so it was not judged"
	whyAuditEnabled  = "the %s answered no enabled value: whether it is on is unknown"
	whyAuditUnread   = "the %s read failed: its settings are unknown"
	whyAuditCapacity = "the capacity of the %s was not understood: whether it is the default is unknown"
	whyAuditUserNone = "%s could not be read for any of the %d user(s)"
	whyAuditPolicyNo = "no policy value could be read: %s"

	factAuditNotRead  = " (the type %s has not yet been read on a live station)"
	factAuditWindow   = "; the trail is full and covers %s (oldest %v, newest %v)"
	factNeverExpires  = "password expiration is never"
	factLogoffOff     = "auto logoff is off"
	factAccountOff    = " (the account is disabled)"
	factLockOutOff    = "lockOutEnabled is false, the type default is true"
	factLoweredPolicy = "%s is %d, below the type default %d"

	noteAuditTruncated = "max_users was reached: users beyond it were not audited, so the count is a lower bound"
)
