package bql

import (
	"fmt"
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The station log (n4_log_summary, #1195): BLogHistoryService writes BLogRecord {logName,
// severity (an int, the java.util.logging level), message, exception} to /<station>/LogHistory
// (niagara-research history-rt BLogRecord.java:27-39, BLogHistoryService.java:78-80). The queries
// are fixed; the only caller text that reaches one is a logger name, checked here. The column
// names are code-certified, not yet read on a station (live check pending).

// LogHistoryName is the history name BLogHistoryService gives the station log.
const LogHistoryName = "LogHistory"

// The fixed log queries: severity, logger and time of every record, and the message of one logger.
const (
	LogRecordsQuery  = "select severity, logName, timestamp.encodeToString"
	LogMessagesQuery = "select message"
)

// MaxLogNameLength bounds a logger name (no source gives a limit; the names seen are short).
const MaxLogNameLength = 200

// logNameRe is the text of a logger name a BQL literal can carry as it is: letters, digits and
// . _ : -, no quote, space, '|', '*' or '$' escape.
var logNameRe = regexp.MustCompile(`^[A-Za-z0-9_.:-]+$`)

// LogNameWhere is the where clause of one logger.
func LogNameWhere(name string) (string, error) {
	if name == "" || len(name) > MaxLogNameLength || !logNameRe.MatchString(name) {
		return "", valueError(fmt.Sprintf("messages_of must be one logger name: letters, digits and . _ : - only, "+
			"at most %d characters, got %s", MaxLogNameLength, pyjson.StrRepr(name)))
	}
	return "logName = '" + name + "'", nil
}
