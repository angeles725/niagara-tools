package readtools_test

// n4_log_summary messages_of (#1195): the most frequent messages of one named logger, the only
// way the tool returns message text.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
)

const logMsgQuery = "|bql:select message where logName = 'platmstp'|view:file:ITableToCsv"

func TestLogSummaryMessagesOfOneLoggerRanksTheMostFrequent(t *testing.T) {
	s := logRig(t, logService, logRepeat(5, "900", "platmstp", 5), 5)
	long := strings.Repeat("x", 250)
	body := "Message\nNo response to MSTP_SET_ADDR\nNo response to MSTP_SET_ADDR\nNo response to MSTP_SET_ADDR\n" +
		"Received NAK\nRecibido NAK\nRecibido NAK\n" + long + "\n"
	s.Station.OrdRoutes = append([]readtoolstest.OrdRoute{{Needle: logMsgQuery, Body: body}}, s.Station.OrdRoutes...)
	out := callOK(t, s, "n4_log_summary", "messages_of", "platmstp", "messages_top", pyjson.IntLiteral("2"))
	got := sent(s)
	if len(got) != 3 || !strings.HasSuffix(got[2], logMsgQuery) || !strings.HasPrefix(got[2], "history:/FakeStation/LogHistory?start=") {
		t.Fatalf("ORDs sent %q", got)
	}
	m := obj2(out, "messages")
	top, _ := field(m, "top").([]any)
	if field(m, "logger") != "platmstp" || field(m, "records_read") != 7 || field(m, "truncated") != false || len(top) != 2 {
		t.Fatalf("messages %s", pyjson.Repr(m))
	}
	first, second := top[0].(*pyjson.Object), top[1].(*pyjson.Object)
	if field(first, "message") != "No response to MSTP_SET_ADDR" || field(first, "count") != 3 ||
		field(second, "message") != "Recibido NAK" || field(second, "count") != 2 {
		t.Errorf("top %s", pyjson.Repr(top))
	}
	if !strings.Contains(pyjson.Str(field(m, "note")), "may hold addresses or names") {
		t.Errorf("note %s", pyjson.Str(field(m, "note")))
	}
}

func TestLogSummaryLongMessagesAreCutAndNeverReturnedByDefault(t *testing.T) {
	s := logRig(t, logService, logRepeat(1, "900", "platmstp", 5), 1)
	s.Station.OrdRoutes = append([]readtoolstest.OrdRoute{{Needle: logMsgQuery, Body: "Message\n" + strings.Repeat("y", 250) + "\n"}}, s.Station.OrdRoutes...)
	out := callOK(t, s, "n4_log_summary", "messages_of", "platmstp")
	top, _ := field(obj2(out, "messages"), "top").([]any)
	text := pyjson.Str(field(top[0].(*pyjson.Object), "message"))
	if len([]rune(text)) != 201 || !strings.HasSuffix(text, "…") {
		t.Errorf("message of %d runes: %q", len([]rune(text)), text)
	}
	if plain := callOK(t, logRig(t, logService, logRepeat(1, "900", "platmstp", 5), 1), "n4_log_summary"); hasField(plain, "messages") {
		t.Errorf("messages without messages_of: %s", pyjson.Repr(plain))
	}
}

func TestLogSummaryAFailedMessagesReadKeepsTheRestOfTheReply(t *testing.T) {
	s := logRig(t, logService, logRepeat(2, "900", "platmstp", 5), 2)
	out := callOK(t, s, "n4_log_summary", "messages_of", "platmstp")
	m := obj2(out, "messages")
	if v, ok := m.Get("top"); !ok || v != nil || !hasField(m, "note") || field(out, "total_records") != 2 {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}
