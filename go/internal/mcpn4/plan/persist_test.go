package plan_test

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

const systemService = "station:|slot:/Services/PlatformServices/SystemService"

// counted is the rig's station that counts the loads of each ORD.
type counted struct {
	*station
	loads map[string]int
	types int // registry reads
}

func (c *counted) LoadTree(ord string, depth int, o box.LoadOptions) (*pyjson.Object, error) {
	c.loads[ord]++
	return c.station.LoadTree(ord, depth, o)
}

// typed is counted with a type registry that declares the SystemService's auto-save period.
type typed struct{ *counted }

func (t typed) LoadTypes(specs []string) (any, error) {
	t.types++
	return node("platform:SystemPlatformService", node("c", []any{node("st", "p", "n", "stationAutoSaveFrequency",
		"v", node("t", "baja:RelTime", "v", "3600000"))})), nil
}

func countedRig(t *testing.T, service *pyjson.Object, typedClient bool) (*rig, *counted) {
	t.Helper()
	r := newRig(t)
	c := &counted{station: r.st, loads: map[string]int{}}
	if service != nil {
		r.st.nodes[systemService] = service
	}
	var client any = c
	if typedClient {
		client = typed{c}
	}
	r.ctx.Session = session.NewSession(client.(session.Client), "FakeStation", "http://fake.invalid", "2", "4.14.0.162", "")
	r.ctx.Session.IdentityVerified = true // as newRig leaves it
	return r, c
}

func service(kv ...any) *pyjson.Object {
	n := node("", node("h", "30", "t", "platform:SystemPlatformService"))
	for i := 0; i < len(kv); i += 2 {
		n.Set(kv[i].(string), node("t", kv[i+1].([2]string)[0], "v", kv[i+1].([2]string)[1]))
	}
	return n
}

func executeSet(t *testing.T, r *rig) *pyjson.Object {
	t.Helper()
	tok := r.dry(t, "n4_set_slot", setArgs())
	text, isErr, out := r.execute(t, "n4_set_slot", setArgs(), tok)
	if isErr {
		t.Fatal(text)
	}
	return out
}

// #1337: a write is live in memory only; its reply says so and when the auto-save puts it on disk.
func TestAWriteReplySaysItIsNotPersistedAndTheAutoSavePeriod(t *testing.T) {
	r, c := countedRig(t, service("stationAutoSaveFrequency", [2]string{"baja:RelTime", "1800000"}), false)
	out := executeSet(t, r)
	note, _ := get(out, "persist_note").(string)
	if get(out, "persisted") != false || get(out, "auto_save_minutes") != 30.0 ||
		!strings.Contains(note, "live now; on disk after the next station save or the auto-save in 30 minutes") ||
		c.loads[systemService] != 1 {
		t.Errorf("%s (loads %d)", pyjson.Repr(out), c.loads[systemService])
	}
}

func TestAWriteReplyOfAPeriodThatCannotBeReadHasNullAndANote(t *testing.T) {
	for name, svc := range map[string]*pyjson.Object{
		"no SystemService":  nil,
		"period not a time": service("stationAutoSaveFrequency", [2]string{"baja:RelTime", "soon"}),
		"period not sent":   service("stationName", [2]string{"baja:String", "x"}),
	} {
		r, c := countedRig(t, svc, false)
		out := executeSet(t, r)
		note, _ := get(out, "persist_note").(string)
		if get(out, "persisted") != false || !has(out, "auto_save_minutes") || get(out, "auto_save_minutes") != nil ||
			!strings.Contains(note, "live now; on disk after the next station save") ||
			!strings.Contains(note, "could not be read") || c.loads[systemService] != 1 {
			t.Errorf("%s: %s", name, pyjson.Repr(out))
		}
	}
}

// A load leaves out a slot at its default: the declared default is read from the registry (the one
// extra read), never assumed.
func TestAPeriodLeftOutByTheLoadIsItsDeclaredDefault(t *testing.T) {
	r, c := countedRig(t, service("stationName", [2]string{"baja:String", "x"}), true)
	out := executeSet(t, r)
	if get(out, "auto_save_minutes") != 60.0 || c.loads[systemService] != 1 {
		t.Errorf("%s (loads %d)", pyjson.Repr(out), c.loads[systemService])
	}
}

func TestAWriteReplyOfAStationWithAutoSaveOffSaysSo(t *testing.T) {
	r, _ := countedRig(t, service("isStationAutoSaveEnabled", [2]string{"baja:Boolean", "false"},
		"stationAutoSaveFrequency", [2]string{"baja:RelTime", "1800000"}), false)
	out := executeSet(t, r)
	note, _ := get(out, "persist_note").(string)
	if get(out, "persisted") != false || get(out, "auto_save_minutes") != nil || !strings.Contains(note, "auto-save is off") {
		t.Errorf("%s", pyjson.Repr(out))
	}
}

// A dry run wrote nothing: its reply is what it was, and it reads nothing for the note.
func TestADryRunReplyHasNoPersistence(t *testing.T) {
	r, c := countedRig(t, service("stationAutoSaveFrequency", [2]string{"baja:RelTime", "1800000"}), false)
	_, _, out := r.call(t, "n4_set_slot", setArgs())
	for _, k := range []string{"persisted", "persist_note", "auto_save_minutes"} {
		if has(out, k) {
			t.Errorf("dry run has %s", k)
		}
	}
	if c.loads[systemService] != 0 {
		t.Errorf("loads %d", c.loads[systemService])
	}
}

func has(o *pyjson.Object, k string) bool { _, ok := o.Get(k); return ok }
