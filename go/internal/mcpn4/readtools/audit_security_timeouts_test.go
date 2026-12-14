package readtools_test

// n4_read_audit(history="security") timeouts (#1536): a count that matches no record is answered by the
// station as a header and no row (live, 4.15.6.20: "count(toString)" alone), which is 0, not "no whole number".

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

func TestReadAuditSecurityTimeoutsIsZeroWhenTheCountAnswersHeaderOnly(t *testing.T) {
	s := secServer(t, secRecords, "4", secFailures, "")
	for i := range s.Station.OrdRoutes {
		if s.Station.OrdRoutes[i].Needle == secTimeout {
			s.Station.OrdRoutes[i].Body = "count(toString)\n" // the live answer of an empty match
		}
	}
	out := callOK(t, s, "n4_read_audit", "history", "security")
	if field(out, "timeouts") != 0 || field(out, "timeouts_note") != nil || field(out, "total_records") != 4 {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestReadAuditSecurityTimeoutsWithAUserFilterIsZeroOnAnEmptyCount(t *testing.T) {
	s := secServer(t, secRecords, "2", "User Name\nmallory\n", "")
	for i := range s.Station.OrdRoutes {
		if s.Station.OrdRoutes[i].Needle == secTimeout {
			s.Station.OrdRoutes[i].Needle = "operation = 'Logout (Timeout)' and userName = 'mallory'"
			s.Station.OrdRoutes[i].Body = "count(toString)\n"
		}
	}
	out := callOK(t, s, "n4_read_audit", "history", "security", "user", "mallory")
	if field(out, "timeouts") != 0 || field(out, "timeouts_note") != nil {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}
