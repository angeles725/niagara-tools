package blackbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func attackChildren(r *Rig, handle string, kids ...*boxstation.Node) {
	r.Station.Do(func(st *boxstation.Station) {
		n := st.ByHandle(handle)
		n.Children = append(n.Children, kids...)
	})
}

func TestSecretDisplayOfASecretStructIsNotShown(t *testing.T) {
	r := verifiedRig(t)
	dev := r.Add("3", "Dev", "baja:Folder")
	attackChildren(r, dev.Handle,
		&boxstation.Node{Name: "password", Type: "baja:StatusString", Display: "FAKE-disp {ok}", Children: []*boxstation.Node{
			{Name: "value", Value: "FAKE-disp"}, {Name: "status", Type: "baja:Status", Value: "0"}}},
		&boxstation.Node{Name: "apiKey", Type: "kitBench:Login", Display: "FAKE-complex", Children: []*boxstation.Node{
			{Name: "enc", Type: "baja:String", Value: "a"}}},
		&boxstation.Node{Name: "smtp", Type: "kitBench:Smtp", Display: "user=a;password=FAKE-outer", Children: []*boxstation.Node{
			{Name: "password", Type: "baja:String", Value: "FAKE-outer"}}})
	if out := r.Srv.Call("n4_read_slots", Args{"ord": Folder + "/Dev"}).Text; strings.Contains(out, "FAKE-") {
		t.Errorf("read_slots shows %s", out)
	}
}

func TestSecretRollbackOfAnUntypedFrozenSlotNeverWritesTheMask(t *testing.T) {
	r := verifiedRig(t)
	r.Station.SetRegistry(map[string]any{
		"kitBench:Web": map[string]any{"p": "baja:Component", "c": []any{
			dfxProp("passwordTimeout", map[string]any{"nm": "p", "t": "baja:RelTime", "d": "0", "v": "0"})}},
		"baja:Component": map[string]any{}})
	web := r.Add("3", "Web", "kitBench:Web")
	attackChildren(r, web.Handle, &boxstation.Node{Name: "passwordTimeout", Value: "60000"})
	done := r.Srv.RunWrite("n4_set_slot", Args{"ord": Folder + "/Web", "slot": "passwordTimeout", "value": "120000",
		"value_type": "baja:Simple", "simple_type": "baja:RelTime"})
	r.Srv.RunWrite("n4_rollback", Args{"batch_id": done["batch_id"]})
	r.Station.Do(func(st *boxstation.Station) {
		n := st.ByHandle(web.Handle).Child("passwordTimeout")
		if n.Value == any("***") {
			t.Errorf("station holds the mask: type %q value %v", n.Type, n.Value)
		}
	})
}

// the two journal lines 515eaa69d~1 writes for a first password set
const attackOldJournal = `{"batch_id": "e1a023da058f4218bee65fbab519e5f9", "ts": "2026-12-22T04:48:02+00:00", "tool": "n4_set_slot", "ops": [{"nm": "s", "h": "10", "n": "password", "b": {"nm": "p", "t": "baja:String", "v": "FAKE-oldpw"}}], "inverse_plan": [{"nm": "s", "h": "10", "n": "password", "b": {"nm": "p", "t": "baja:String", "v": ""}}], "station_name": "FakeStation", "phase": "intent", "targets": {"station:|slot:/Folder/Dev": "10"}}
{"batch_id": "e1a023da058f4218bee65fbab519e5f9", "ts": "2026-12-22T04:48:02+00:00", "phase": "result", "accepted": [], "inverse": [{"nm": "s", "h": "10", "n": "password", "b": {"nm": "p", "t": "baja:String", "v": ""}}], "verdict": "verified"}
`

func TestSecretRollbackOfAnOldJournalNeverRepeatsItsValue(t *testing.T) {
	r := verifiedRig(t)
	dev := r.Add("3", "Dev", "baja:Folder")
	r.Set(dev.Handle, "password", map[string]any{"nm": "p", "t": "baja:String", "v": "FAKE-oldpw"})
	if err := os.MkdirAll(r.StateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.StateDir, "journal.jsonl"), []byte(attackOldJournal), 0o600); err != nil {
		t.Fatal(err)
	}
	res := r.Srv.Call("n4_rollback", Args{"batch_id": "e1a023da058f4218bee65fbab519e5f9"})
	if strings.Contains(res.Text, "FAKE-") {
		t.Errorf("reply: %s", res.Text)
	}
	if a := jsonText(r.Lines("audit.jsonl")); strings.Contains(a, "FAKE-") {
		t.Errorf("audit: %s", a)
	}
}

func TestSecretMstpFrozenTokenCountersStillRead(t *testing.T) {
	r, _ := mstpRig(t, []mstpPort{{name: "P1", netNum: 2, addr: 1, maxMstr: 60,
		tokens: [][2]string{{"receivedTokens", "12.5"}, {"generatedTokens", "3"}}}}, nil)
	r.Station.Do(func(st *boxstation.Station) {
		tok := st.Root().Child("Drivers").Child("BacnetNetwork").Child("bacnetComm").Child("network").Child("P1").Child("Tokens")
		tok.Child("receivedTokens").Type, tok.Child("generatedTokens").Type = "", ""
	})
	tok := tokensPort(t, r.Srv.OK("n4_mstp_report", Args{"counters": true}), "P1")
	if tok["received_tokens"] != 12.5 || tok["generated_tokens"] != 3.0 {
		t.Errorf("tokens = %v", tok)
	}
}

func TestSecretNamesOfPlainStringPasswords(t *testing.T) {
	r := verifiedRig(t)
	dev := r.Add("3", "Dev", "baja:Folder")
	for _, k := range []string{"fieldBusPassword", "SNMPcommunity", "SMTPpwd", "APIkey", "readCommunityString", "userPasscode"} {
		attackChildren(r, dev.Handle, &boxstation.Node{Name: k, Type: "baja:String", Value: "FAKE-" + k})
	}
	if out := r.Srv.Call("n4_read_slots", Args{"ord": Folder + "/Dev"}).Text; strings.Contains(out, "FAKE-") {
		t.Errorf("read_slots shows %s", out)
	}
}

func TestSecretRenameDoesNotUnmaskAPlainStringPassword(t *testing.T) {
	r := verifiedRig(t)
	dev := r.Add("3", "Dev", "baja:Folder")
	attackChildren(r, dev.Handle, &boxstation.Node{Name: "devicePassword", Type: "baja:String", Value: "FAKE-renamed"})
	args := Args{"items": []any{map[string]any{"parent_ord": Folder + "/Dev", "name": "devicePassword", "new_name": "label"}}}
	if res := r.Srv.Call("n4_rename_component", args); res.IsError {
		return
	}
	r.Srv.RunWrite("n4_rename_component", args)
	if out := r.Srv.Call("n4_read_slots", Args{"ord": Folder + "/Dev"}).Text; strings.Contains(out, "FAKE-") {
		t.Errorf("read_slots shows %s", out)
	}
}
