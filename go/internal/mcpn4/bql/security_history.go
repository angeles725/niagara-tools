package bql

import (
	"fmt"
	"slices"
	"strings"
)

// Login records (station-audits S14, n4_users_audit): BAuthenticationService audits each login
// attempt as an AuditEvent "Login" or "Login Failure" (BAuthenticationService.auditLoginAttempt);
// BAuditHistoryService.checkSecurityAudit sends Login, Logout, Login Failure and Logout (Timeout)
// to the security auditor instead of the AuditHistory, and BSecurityAuditHistorySource keeps them
// in /<station>/SecurityHistory as BSecurityAuditRecord {timestamp, operation, userName, message}.
// The query is fixed: no operator text reaches it.

// SecurityHistoryName is the history name BSecurityAuditHistorySource gives the security trail.
const SecurityHistoryName = "SecurityHistory"

// The fixed login query: one row per successful login, newest first, read by position.
const (
	LoginRecordsQuery = "select timestamp.encodeToString, userName"
	LoginWhere        = "operation = 'Login'"
)

// The fixed security read (#1197): the four BSecurityAuditRecord columns by position, newest first.
// The names are from the research corpus (4.14.0.162: BSecurityAuditRecord.java), not yet read on a
// live station.
const (
	SecurityRecordsQuery = "select timestamp.encodeToString, operation, userName, message"
	// SecurityFailuresQuery reads the user of each failed login, for the per-user count.
	SecurityFailuresQuery = "select userName"
	SecurityCountQuery    = "select count(*)"
	// SecurityFailureWhere and SecurityTimeoutWhere pick the two operations the reply counts.
	SecurityFailureWhere = "operation = 'Login Failure'"
	SecurityTimeoutWhere = "operation = 'Logout (Timeout)'"
)

// SecurityOperations are the operations SecurityHistory holds (BAuditHistoryService.checkSecurityAudit:
// Login, Logout, Login Failure, Logout (Timeout) and Recategorized only there; Changed and Invoked
// when the slot's facets carry security=true, also in the AuditHistory).
var SecurityOperations = []string{"Login", "Logout", "Login Failure", "Logout (Timeout)", "Recategorized",
	"Changed", "Invoked"}

// SecurityOnlyOperations are the ones the AuditHistory never holds.
var SecurityOnlyOperations = []string{"Login", "Logout", "Login Failure", "Logout (Timeout)", "Recategorized"}

const secOpRule = "operation must be one of %s for history=\"security\", got %q"

// SecurityWhere is the where clause of a user and an operation over SecurityHistory ("" for none);
// both are checked on their decoded form first.
func SecurityWhere(user, operation string) (string, error) {
	var conds []string
	if user != "" {
		c, err := SecurityUserWhere(user)
		if err != nil {
			return "", err
		}
		conds = append(conds, c)
	}
	if operation != "" {
		if !slices.Contains(SecurityOperations, operation) {
			return "", valueError(fmt.Sprintf(secOpRule, strings.Join(SecurityOperations, ", "), operation))
		}
		conds = append(conds, "operation = '"+operation+"'")
	}
	return strings.Join(conds, " and "), nil
}

// SecurityUserWhere is the userName condition of a checked user name.
func SecurityUserWhere(user string) (string, error) {
	if !auditUserRe.MatchString(user) {
		return "", valueError(fmt.Sprintf(auditUserRule, user))
	}
	if err := checkLiteral("user", user, user); err != nil {
		return "", err
	}
	return "userName = '" + user + "'", nil
}
