package writeops_test

// The rig of the n4_alarm_note and n4_alarm_force_clear tests: an in-memory alarm database
// answering the two BQL reads of the tools and the alarm channel's addNoteToAlarms and forceClear,
// behind the write engine (newOpsRig).

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// opsDB is the station: per record its source, notes cell, source and ack state tags and who
// force cleared it. ords and calls keep what reached it.
type opsDB struct {
	source, notes, srcState, ackState, cleared map[string]string
	refuse                                     []any  // what the channel answers: the classes the user may not change
	noApply                                    bool   // the channel leaves the records unchanged
	vanish                                     bool   // forceClear removes the records
	classes                                    string // the answer to the alarm class query
	ords, calls                                []string
}

func newOpsDB() *opsDB {
	return &opsDB{
		source: map[string]string{u1: "local:|station:|slot:/Services/A", u2: "slot:/Services/B/C", u3: "slot:/Services/A",
			u4: "local:|station:|slot:/Drivers/BenchModbus/D066", u5: "local:|station:|h:12"},
		notes:    map[string]string{u3: "## 2026-12-10T08:00:00.000-06:00 - op ##seen"},
		srcState: map[string]string{u1: "offnormal", u2: "offnormal", u3: "normal", u4: "offnormal", u5: "offnormal"},
		ackState: map[string]string{u1: "unacked", u2: "acked", u3: "acked", u4: "unacked", u5: "unacked"},
		cleared:  map[string]string{}, refuse: []any{}}
}

// GetOrd answers the two selects of the tools with the records the clause names that exist.
func (d *opsDB) GetOrd(ord string, _ float64, _ int) (string, bool, error) {
	d.ords = append(d.ords, ord)
	if strings.Contains(ord, "from alarm:AlarmClass") {
		return d.classes, false, nil
	}
	var b strings.Builder
	forClear := strings.Contains(ord, "alarmData.forceCleared")
	if forClear {
		b.WriteString("Uuid,Source,Source State,Ack State,Force Cleared\n")
	} else {
		b.WriteString("Uuid,Source,Notes\n")
	}
	for _, m := range uuidInOrd.FindAllStringSubmatch(ord, -1) {
		id := m[1]
		if _, ok := d.source[id]; !ok || d.gone(id) {
			continue
		}
		if forClear {
			fmt.Fprintf(&b, "%s,%s,%s,%s,%s\n", id, d.source[id], d.srcState[id], d.ackState[id], orNull(d.cleared[id]))
		} else {
			fmt.Fprintf(&b, "%s,%s,\"%s\"\n", id, d.source[id], strings.ReplaceAll(orNull(d.notes[id]), `"`, `""`))
		}
	}
	return b.String(), false, nil
}

func orNull(s string) string {
	if s == "" {
		return "NULL"
	}
	return s
}

// gone is a record forceClear removed (vanish).
func (d *opsDB) gone(id string) bool { return d.vanish && d.srcState[id] == "removed" }

func (d *opsDB) Call(channel, key string, body any) (any, error) {
	d.calls = append(d.calls, channel+" "+key+" "+pyjson.Repr(body))
	o := body.(*pyjson.Object)
	ids, _ := o.Get("ids")
	text, _ := o.Get("notes")
	for _, id := range ids.([]any) {
		id := id.(string)
		switch {
		case d.noApply:
		case key == "addNoteToAlarms":
			// The station adds "## <time> - <user> ##\n<note>\n\n" in front; the CSV read drops the newlines.
			d.notes[id] = "## 2026-12-11T10:00:00.000-06:00 - API ##" + strings.NewReplacer("\r", "", "\n", "").Replace(text.(string)) + d.notes[id]
		case key == "forceClear":
			d.srcState[id], d.ackState[id], d.cleared[id] = "normal", "acked", "admin"
			if d.vanish {
				d.srcState[id] = "removed"
			}
		}
	}
	return d.refuse, nil
}

func (d *opsDB) LoadTree(string, int, box.LoadOptions) (*pyjson.Object, error) { return nil, nil }
func (d *opsDB) SSC(string, any) (any, error)                                  { panic("no ssc op") }
func (d *opsDB) Sync(any) (any, error)                                         { panic("no sync op") }
func (d *opsDB) ClearHandles()                                                 {}
func (d *opsDB) Close()                                                        {}

// opsReadsOnly is a station client that can read alarms but cannot Call a channel.
type opsReadsOnly struct{ db *opsDB }

func (r opsReadsOnly) GetOrd(o string, t float64, m int) (string, bool, error) {
	return r.db.GetOrd(o, t, m)
}
func (r opsReadsOnly) LoadTree(string, int, box.LoadOptions) (*pyjson.Object, error) { return nil, nil }
func (r opsReadsOnly) SSC(string, any) (any, error)                                  { panic("no ssc") }
func (r opsReadsOnly) Sync(any) (any, error)                                         { panic("no sync") }
func (r opsReadsOnly) ClearHandles()                                                 {}
func (r opsReadsOnly) Close()                                                        {}

// opsRig is a write server on client with its state dir and state.
type opsRig struct {
	srv   *jsonrpc.Server
	dir   string
	state *plan.State
}

// newOpsRig is a connected, identity-verified write server of the given product version, scoped
// to scopes.
func newOpsRig(t *testing.T, client session.Client, version string, scopes ...string) *opsRig {
	t.Helper()
	r := &opsRig{dir: filepath.Join(t.TempDir(), "state")}
	var err error
	if r.state, err = plan.NewState(scopes, r.dir, 300, 200); err != nil {
		t.Fatal(err)
	}
	ctx := session.New(session.Config{AllowWrites: true})
	ctx.Session = session.NewSession(client, "FakeStation", "http://fake.invalid", "2", version, "")
	r.srv = jsonrpc.New(registry.Default())
	r.srv.Ctx = ctx
	writeops.Register(r.srv, &plan.Engine{Ctx: ctx, State: r.state})
	return r
}

// call is one call of tool: the text, whether it is an error, and structuredContent.
func (r *opsRig) call(t *testing.T, tool string, kv ...any) (string, bool, *pyjson.Object) {
	t.Helper()
	reply := r.srv.Dispatch(obj("id", 1, "method", "tools/call", "params", obj("name", tool, "arguments", obj(kv...))))
	res, ok := reply.Get("result")
	if !ok {
		t.Fatalf("%s: %s", tool, pyjson.Repr(reply))
	}
	content := get(res.(*pyjson.Object), "content").([]any)
	sc, _ := get(res.(*pyjson.Object), "structuredContent").(*pyjson.Object)
	return get(content[0].(*pyjson.Object), "text").(string), get(res.(*pyjson.Object), "isError") == true, sc
}

// both is a dry run of kv, then its execution with the token.
func (r *opsRig) both(t *testing.T, tool string, kv ...any) (*pyjson.Object, *pyjson.Object) {
	t.Helper()
	text, isErr, dry := r.call(t, tool, kv...)
	if isErr {
		t.Fatalf("dry run: %s", text)
	}
	text, isErr, out := r.call(t, tool, append(kv, "dry_run", false, "confirmation_token", get(dry, "confirmation_token"))...)
	if isErr {
		t.Fatalf("execute: %s", text)
	}
	return dry, out
}
