package blackbox

// No tool records or shows the value of a slot that holds a secret (a made-up FAKE- value here).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// secretRig holds Dev with three secrets: a dynamic Password slot, a frozen password the load
// leaves untyped, and one wrapped in a UsernameAndPassword; and a password setting, no secret.
func secretRig(t *testing.T) *Rig {
	r := verifiedRig(t)
	dev := r.Add("3", "Dev", "baja:Folder")
	r.Station.Do(func(st *boxstation.Station) {
		n := st.ByHandle(dev.Handle)
		n.Children = append(n.Children,
			&boxstation.Node{Name: "pwd", Type: "baja:Password", Value: "FAKE-dynamic"},
			&boxstation.Node{Name: "password", Value: "FAKE-frozen"},
			&boxstation.Node{Name: "passwordHistoryLength", Value: "5"},
			&boxstation.Node{Name: "auth", Type: "baja:UsernameAndPassword", Children: []*boxstation.Node{
				{Name: "username", Type: "baja:String", Value: "operator"},
				{Name: "password", Value: "FAKE-wrapped"}}})
	})
	return r
}

// noSecret fails when a made-up secret is in any of seen, the journal or the audit log.
func noSecret(t *testing.T, r *Rig, seen ...any) {
	t.Helper()
	seen = append(seen, r.Lines("journal.jsonl"), r.Lines("audit.jsonl"))
	for _, v := range seen {
		if text := jsonText(v); strings.Contains(text, "FAKE-") {
			t.Fatalf("a secret value leaked: %s", text)
		}
	}
}

func namesSlots(t *testing.T, v any, slots ...string) {
	t.Helper()
	for _, s := range slots {
		if !strings.Contains(jsonText(v), s) {
			t.Errorf("%s does not name the secret slot %s", jsonText(v), s)
		}
	}
}

func TestRemoveRecordsNoSecretAndSaysWhatARollbackWillNotBringBack(t *testing.T) {
	t.Parallel()
	r := secretRig(t)
	args := removeArgs("Dev")
	dry := r.Srv.Dry("n4_remove_component", args)
	namesSlots(t, planOf(dry)["notes"], "pwd, password, auth/password")
	done := r.Srv.OK("n4_remove_component", Execute(args, dry["confirmation_token"]))
	noSecret(t, r, dry, done)
	back := Args{"batch_id": done["batch_id"]}
	plan := r.Srv.Dry("n4_rollback", back)
	namesSlots(t, planOf(plan)["notes"], "pwd, password, auth/password")
	restored := r.Srv.OK("n4_rollback", Execute(back, plan["confirmation_token"]))
	if restored["verdict"] != "partial" {
		t.Errorf("verdict = %v (%v)", restored["verdict"], restored)
	}
	namesSlots(t, restored["secrets_not_restored"], "pwd", "password", "auth/password")
	noSecret(t, r, plan, restored)
}

func TestSetSlotRefusesASecretSlotForEveryValueType(t *testing.T) {
	t.Parallel()
	r := secretRig(t)
	dev := Folder + "/Dev"
	for _, slot := range []string{"pwd", "password", "auth/password"} {
		for _, valueType := range []string{"baja:Simple", "baja:String", "baja:Boolean"} {
			value := any("FAKE-new")
			if valueType == "baja:Boolean" {
				value = true
			}
			args := Args{"ord": dev, "slot": slot, "value": value, "value_type": valueType}
			text := r.Srv.Err("n4_set_slot", args)
			if !strings.Contains(text, "holds a secret") && valueType == "baja:Simple" {
				t.Errorf("%s as %s: %s", slot, valueType, text)
			}
			noSecret(t, r, text)
		}
	}
	batch := Args{"writes": []any{
		map[string]any{"ord": dev, "slot": "auth/username", "value": "other", "value_type": "baja:String"},
		map[string]any{"ord": dev, "slot": "pwd", "value": "FAKE-batch", "value_type": "baja:Simple"}}}
	text := r.Srv.Err("n4_set_slot", batch)
	if !strings.Contains(text, "writes[1]") || !strings.Contains(text, "holds a secret") {
		t.Errorf("batch: %s", text)
	}
	noSecret(t, r, text)
}

func TestAValueOfARefusedWriteWhoseSlotWasNeverReadStaysOutOfTheAudit(t *testing.T) {
	t.Parallel()
	r := secretRig(t)
	for _, args := range []Args{
		{"ord": "station:|slot:/Elsewhere", "slot": "key", "value": "FAKE-scope", "value_type": "baja:Simple"},
		{"ord": Folder + "/Dev", "slot": "pwd", "value": "FAKE-coerce", "value_type": "baja:Double"},
	} {
		noSecret(t, r, r.Srv.Err("n4_set_slot", args))
	}
}

func TestCopyAndReplicateLeaveSecretsOut(t *testing.T) {
	t.Parallel()
	r := secretRig(t)
	r.Add("3", "Target", "baja:Folder")
	for tool, args := range map[string]Args{
		"n4_copy_component": {"parent_ord": Folder, "name": "Dev", "new_names": []any{"Dev2"}},
		"n4_replicate_points": {"source_parent_ord": Folder, "points": []any{"Dev"},
			"targets": []any{map[string]any{"parent_ord": Folder + "/Target"}}},
	} {
		dry := r.Srv.Dry(tool, args)
		namesSlots(t, planOf(dry)["notes"], "pwd, password, auth/password")
		done := r.Srv.OK(tool, Execute(args, dry["confirmation_token"]))
		if done["verdict"] != "partial" {
			t.Errorf("%s verdict = %v (%v)", tool, done["verdict"], done)
		}
		namesSlots(t, done["secrets_not_written"], "pwd", "auth/password")
		noSecret(t, r, dry, done)
	}
}

func TestReadSlotsShowsNoSecretValue(t *testing.T) {
	t.Parallel()
	r := secretRig(t)
	for _, ord := range []string{Folder + "/Dev", Folder + "/Dev/auth"} {
		got := r.Srv.OK("n4_read_slots", Args{"ord": ord})
		noSecret(t, r, got)
		namesSlots(t, got, `"value":"***"`)
	}
	namesSlots(t, r.Srv.OK("n4_read_slots", Args{"ord": Folder + "/Dev"}), `"value":"5"`)
}

func TestRemovingASecretSlotItselfSaysItIsNotRecorded(t *testing.T) {
	t.Parallel()
	r := secretRig(t)
	for _, slot := range []string{"pwd", "password"} {
		args := Args{"parent_ord": Folder + "/Dev", "name": slot}
		dry := r.Srv.Dry("n4_remove_component", args)
		namesSlots(t, planOf(dry)["notes"], "will not bring them back: "+slot)
		noSecret(t, r, dry)
	}
}

// A journal written by an earlier version may hold a secret: it is neither shown nor replayed.
func TestAnOldJournalSecretIsNotShownAgain(t *testing.T) {
	t.Parallel()
	r := verifiedRig(t)
	dev := r.Add("3", "Dev", "baja:Folder")
	r.Set(dev.Handle, "tmp", map[string]any{"nm": "p", "t": "baja:String", "v": "FAKE-old"})
	args := removeArgs("Dev")
	dry := r.Srv.Dry("n4_remove_component", args)
	done := r.Srv.OK("n4_remove_component", Execute(args, dry["confirmation_token"]))
	file := filepath.Join(r.StateDir, "journal.jsonl")
	lines, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	old := strings.ReplaceAll(string(sealField.ReplaceAll(lines, nil)), "baja:String", "baja:Password")
	if err := os.WriteFile(file, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	text := r.Srv.Err("n4_rollback", Args{"batch_id": done["batch_id"]})
	namesSlots(t, text, "holds a secret value in the journal (slot Dev/tmp)")
	if strings.Contains(text, "FAKE-") {
		t.Errorf("the refusal shows the value: %s", text)
	}
}

func TestTheUnwrittenJournalWarningHoldsNoSecret(t *testing.T) {
	t.Parallel()
	r := secretRig(t)
	args := removeArgs("Dev")
	dry := r.Srv.Dry("n4_remove_component", args)
	journal := filepath.Join(r.StateDir, "journal.jsonl")
	r.Station.SetHook(func(map[string]any) (int, []byte) {
		// once the intent is written, a directory takes the journal's place: the result cannot be
		if info, err := os.Stat(journal); err == nil && info.Mode().IsRegular() {
			if os.Rename(journal, journal+".intent") == nil {
				_ = os.Mkdir(journal, 0o700)
			}
		}
		return 0, nil
	})
	done := r.Srv.OK("n4_remove_component", Execute(args, dry["confirmation_token"]))
	if text := jsonText(done["warnings"]); !strings.Contains(text, "inverse ops:") {
		t.Fatalf("warnings = %s (%v)", text, done)
	}
	intent, err := os.ReadFile(journal + ".intent")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{jsonText(done), string(intent), jsonText(r.Lines("audit.jsonl"))} {
		if strings.Contains(v, "FAKE-") {
			t.Fatalf("a secret value leaked: %s", v)
		}
	}
}

func TestAnArgumentInvokeActionRefusesIsInNoAuditLine(t *testing.T) {
	t.Parallel()
	r := secretRig(t)
	for _, action := range []string{"changePassword", "set"} {
		args := Args{"ord": Folder + "/Dev", "action": action, "arg": "FAKE-arg", "arg_type": "baja:Password"}
		noSecret(t, r, r.Srv.Err("n4_invoke_action", args))
	}
}
