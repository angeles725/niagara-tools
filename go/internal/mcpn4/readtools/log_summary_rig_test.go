package readtools_test

// The fake station of the n4_log_summary tests (#1195): the LogHistoryService read, the records
// of /FakeStation/LogHistory and their count. The column names are not read on a live station
// (unverified); the cells are the text a 4.14 export is expected to give.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

const (
	logService = "slot:/Services/LogHistoryService,true,info\n"
	logHead    = "Severity,Log Name,Encode To String\n"
	logSvcHead = "Slot Path,Enabled,Encode To String\n"
	logRows    = "history:/FakeStation/LogHistory?start=2026-11-15T18:00:00.000Z|bql:select severity, logName, timestamp.encodeToString"
)

// logRec is one record: severity (text as the station gives it), logger, time.
type logRec struct{ sev, logger, at string }

// logBody is the answer of the records read, newest first as listed.
func logBody(recs []logRec) string {
	var b strings.Builder
	b.WriteString(logHead)
	for _, r := range recs {
		fmt.Fprintf(&b, "%s,%s,%s\n", r.sev, r.logger, r.at)
	}
	return b.String()
}

// logMinute is the encodeToString text of 2026-11-16 at 10:mm in the station's zone.
func logMinute(m int) string { return fmt.Sprintf("2026-11-16T10:%02d:00.000-06:00", m) }

// logRepeat is n records of one logger and severity, from minute first down.
func logRepeat(n int, sev, logger string, first int) []logRec {
	var out []logRec
	for i := 0; i < n; i++ {
		out = append(out, logRec{sev, logger, logMinute(first - i%(first+1))})
	}
	return out
}

// logRig connects a station at 2026-11-16T18:00Z whose LogHistoryService read answers service
// ("" for none), whose records read answers recs and whose count answers count.
func logRig(t *testing.T, service string, recs []logRec, count int) *readtoolstest.Server {
	t.Helper()
	fixedNow(t, "2026-11-16T18:00:00Z")
	st := readtoolstest.NewStation()
	st.NoAbout = true
	s := readtoolstest.NewServer(st, session.Config{})
	st.OrdRoutes = []readtoolstest.OrdRoute{
		{Needle: "from history:LogHistoryService", Body: logSvcHead + service},
		{Needle: "LogHistory?start=2026-11-15T18:00:00.000Z|bql:select count(*)", Body: fmt.Sprintf("count(toString)\n%d\n", count)},
		{Needle: "|bql:select severity", Body: logBody(recs)},
	}
	s.Connect(t)
	return s
}
