package readtools_test

// n4_read_alarms, retro lab-415-alarms-and-kit-module Δ6: msg_text_resolved, the %alarmData.<key>%
// tokens of msg_text replaced from one more select over the same alarm: ORD.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

const (
	dataSelect = "alarm:|bql:select uuid, "
	dataOrder  = " where " + alarmOpen + " order by timestamp desc|view:file:ITableToCsv"
)

// textServer is a station whose open alarms hold the msg texts (uuid u1, u2, ...), answering the
// alarmData read with dataBody (code dataCode when not 0).
func textServer(t *testing.T, texts []string, dataBody string, dataCode int) *readtoolstest.Server {
	t.Helper()
	var b strings.Builder
	b.WriteString("Timestamp,Uuid,Source,Source State,Ack State,Alarm Class,Priority,Msg Text,E,E,E\n")
	for i, text := range texts {
		fmt.Fprintf(&b, "15 nov 2026 18:00:%02d CST,u%d,local:|station:|slot:/D%d,Offnormal,Unacked,defaultAlarmClass,255,%q,"+
			"2026-11-15T18:00:00.000-06:00,1969-12-31T18:00:00.000-06:00,1969-12-31T18:00:00.000-06:00\n",
			i, i+1, i+1, strings.ReplaceAll(text, `"`, `""`))
	}
	s := readtoolstest.NewServer(readtoolstest.NewStation(), session.Config{})
	s.Connect(t)
	s.Station.OrdRoutes = []readtoolstest.OrdRoute{
		{Needle: dataSelect + "alarmData.", Body: dataBody, Code: dataCode},
		{Needle: "select count(*)", Body: fmt.Sprintf("count(toString)\n%d\n", len(texts))},
		{Needle: "order by timestamp desc", Body: b.String()},
	}
	return s
}

func rowsOf(out *pyjson.Object) []*pyjson.Object {
	var rows []*pyjson.Object
	for _, r := range field(out, "rows").([]any) {
		rows = append(rows, r.(*pyjson.Object))
	}
	return rows
}

func TestReadAlarmsResolvesAlarmDataTokensFromOneSecondSelect(t *testing.T) {
	s := textServer(t, []string{
		"%alarmData.sourceName% HIGH %alarmData.presentValue% > %alarmData.highLimit%",
		"%lexicon(driver:pingFail)% 100%% %alarmData.sourceName% %alarmData.mode% %alarmData.gone%",
	}, "Uuid,Source Name,Present Value,High Limit,Mode,Gone\n"+
		"u1,I,\"60,0\",\"50,0\",Heating,NULL\nu2,J,\"99,0\",\"50,0\",Heating,NULL\n", 0)
	out := callOK(t, s, "n4_read_alarms")
	wantData := dataSelect + "alarmData.sourceName, alarmData.presentValue, alarmData.highLimit, alarmData.mode, alarmData.gone" +
		dataOrder
	got := sent(s)
	if len(got) != 3 || got[1] != wantData {
		t.Fatalf("ORDs sent %q, want one alarmData select %q", got, wantData)
	}
	rows := rowsOf(out)
	if got := field(rows[0], "msg_text_resolved"); got != "I HIGH 60,0 > 50,0" {
		t.Errorf("row 1 resolved %q", got)
	}
	if got := field(rows[0], "msg_text"); got != "%alarmData.sourceName% HIGH %alarmData.presentValue% > %alarmData.highLimit%" {
		t.Errorf("row 1 msg_text %q", got)
	}
	if _, ok := rows[0].Get("msg_text_unresolved"); ok {
		t.Errorf("row 1 lists unresolved keys: %s", pyjson.Repr(rows[0]))
	}
	// the lexicon pattern and %% stay as written; a NULL key stays and is listed
	if got := field(rows[1], "msg_text_resolved"); got != "%lexicon(driver:pingFail)% 100%% J Heating %alarmData.gone%" {
		t.Errorf("row 2 resolved %q", got)
	}
	if got := pyjson.Repr(field(rows[1], "msg_text_unresolved").([]any)); got != "['gone']" {
		t.Errorf("row 2 unresolved %s", got)
	}
	if _, ok := out.Get("msg_text_resolved_note"); ok {
		t.Errorf("a note on success: %s", pyjson.Repr(out))
	}
}

func TestReadAlarmsLeavesAKeyTheSecondSelectDoesNotAnswerAsWritten(t *testing.T) {
	// u2 has no row in the answer: its key stays and is listed
	s := textServer(t, []string{"%alarmData.sourceName%", "%alarmData.sourceName%"}, "Uuid,Source Name\nu1,I\n", 0)
	rows := rowsOf(callOK(t, s, "n4_read_alarms"))
	if field(rows[0], "msg_text_resolved") != "I" || field(rows[1], "msg_text_resolved") != "%alarmData.sourceName%" ||
		pyjson.Repr(field(rows[1], "msg_text_unresolved").([]any)) != "['sourceName']" {
		t.Errorf("rows %s | %s", pyjson.Repr(rows[0]), pyjson.Repr(rows[1]))
	}
	if n := len(sent(s)); n != 3 {
		t.Errorf("%d ORDs sent, want one read, one alarmData select, one count", n)
	}
}

func TestReadAlarmsSendsNoSecondSelectWithoutAValidAlarmDataKey(t *testing.T) {
	texts := []string{"Ping Failed, retry", "%lexicon(driver:pingFail)% 100%%", "%alarmData.x' or '1'='1% %alarmData.a-b% %parent.name%",
		"%alarmData.% %alarmData.a.b%"}
	s := textServer(t, texts, "", 500)
	out := callOK(t, s, "n4_read_alarms")
	if got := sent(s); len(got) != 2 {
		t.Errorf("ORDs sent %q, want the read and the count only", got)
	}
	for i, row := range rowsOf(out) {
		if got := field(row, "msg_text_resolved"); got != texts[i] {
			t.Errorf("row %d resolved %q, want its msg_text", i+1, got)
		}
		if _, ok := row.Get("msg_text_unresolved"); ok {
			t.Errorf("row %d lists unresolved keys", i+1)
		}
	}
	if _, ok := out.Get("msg_text_resolved_note"); ok {
		t.Errorf("a note without a read: %s", pyjson.Repr(out))
	}
}

func TestReadAlarmsReadsAtMostTwentyAlarmDataKeys(t *testing.T) {
	var text, header, values strings.Builder
	header.WriteString("Uuid")
	values.WriteString("u1")
	var cols []string
	for i := 1; i <= 25; i++ {
		fmt.Fprintf(&text, "%%alarmData.k%d%% ", i)
		if i <= 20 {
			cols = append(cols, fmt.Sprintf("alarmData.k%d", i))
			header.WriteString(",c")
			fmt.Fprintf(&values, ",v%d", i)
		}
	}
	s := textServer(t, []string{text.String()}, header.String()+"\n"+values.String()+"\n", 0)
	out := callOK(t, s, "n4_read_alarms")
	if got := sent(s)[1]; got != dataSelect+strings.Join(cols, ", ")+dataOrder {
		t.Errorf("second select %q", got)
	}
	row := rowsOf(out)[0]
	missing := field(row, "msg_text_unresolved").([]any)
	note, _ := field(out, "msg_text_resolved_note").(string)
	if len(missing) != 5 || missing[0] != "k21" || !strings.Contains(note, "first 20 of 25") ||
		!strings.HasPrefix(field(row, "msg_text_resolved").(string), "v1 v2 ") ||
		!strings.HasSuffix(field(row, "msg_text_resolved").(string), "v20 %alarmData.k21% %alarmData.k22% %alarmData.k23% %alarmData.k24% %alarmData.k25% ") {
		t.Errorf("missing %v, note %q, resolved %q", missing, note, field(row, "msg_text_resolved"))
	}
}

func TestReadAlarmsKeepsTheRowsWhenTheAlarmDataReadFails(t *testing.T) {
	texts := []string{"%alarmData.sourceName% HIGH", "plain text"}
	s := textServer(t, texts, "", 400)
	out := callOK(t, s, "n4_read_alarms")
	rows := rowsOf(out)
	note, _ := field(out, "msg_text_resolved_note").(string)
	if v, ok := rows[0].Get("msg_text_resolved"); !ok || v != nil || field(rows[0], "msg_text") != texts[0] {
		t.Errorf("row 1 %s", pyjson.Repr(rows[0]))
	}
	if field(rows[1], "msg_text_resolved") != "plain text" || !strings.Contains(note, "HTTP 400") ||
		field(out, "row_count") != 2 || field(out, "total") != 2 {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}
