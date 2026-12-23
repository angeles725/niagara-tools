package blackbox

// A config bound to a slot that may hold a secret is one, however the station lets the binding reach it.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func rvStr(v string) map[string]any { return map[string]any{"nm": "p", "t": "baja:String", "v": v} }

func rvBind(r *Rig, cfg, name, src, target, slot string) {
	b := r.Add(cfg, name, "template:ConfigBinding")
	for k, v := range map[string]string{"sourceSlot": src, "targetOrd": target, "targetSlot": slot} {
		r.Set(b.Handle, k, rvStr(v))
	}
}

// rvGolden is Golden{Part{door: Password}, templateConfig{code: "FAKE-code"}}.
func rvGolden(t *testing.T) (r *Rig, golden, part, cfg string) {
	r = verifiedRig(t)
	g := r.Add("3", "Golden", "baja:Component")
	p := r.Add(g.Handle, "Part", "baja:Component")
	c := r.Add(g.Handle, "templateConfig", "template:TemplateConfig")
	r.Set(c.Handle, "code", rvStr("FAKE-code"))
	r.Set(p.Handle, "door", map[string]any{"nm": "p", "t": "baja:Password", "v": "x"})
	return r, g.Handle, p.Handle, c.Handle
}

// rvNoLeak runs tool (dry run, then confirmed when accepted) and fails on any FAKE- password.
func rvNoLeak(t *testing.T, r *Rig, tool string, args Args) {
	t.Helper()
	res := r.Srv.Call(tool, args)
	text := res.Text + jsonText(res.Structured)
	if !res.IsError {
		done := r.Srv.Call(tool, Execute(args, res.Structured["confirmation_token"]))
		text += done.Text + jsonText(done.Structured)
	}
	text += jsonText(r.Lines("journal.jsonl")) + jsonText(r.Lines("audit.jsonl"))
	for _, s := range []string{"FAKE-code", "FAKE-newpw"} {
		if strings.Contains(text, s) {
			t.Errorf("%s shows %s", tool, s)
		}
	}
}

func rvSet(ord, slot string) Args {
	return Args{"ord": ord, "slot": slot, "value": "FAKE-newpw", "value_type": "baja:String"}
}

func rvCopy(name string) Args {
	return Args{"parent_ord": Folder, "name": name, "new_names": []any{name + "2"}}
}

func rvBoth(t *testing.T, r *Rig) {
	t.Helper()
	rvNoLeak(t, r, "n4_set_slot", rvSet(Folder+"/Golden/templateConfig", "code"))
	rvNoLeak(t, r, "n4_copy_component", rvCopy("Golden"))
}

func TestBoundSecretByRelativeSlotPath(t *testing.T) {
	r, _, part, cfg := rvGolden(t)
	rvBind(r, cfg, "bind_code", "code", "h:"+part, "door")
	rvNoLeak(t, r, "n4_set_slot", rvSet(Folder+"/Golden", "templateConfig/code"))
}

func TestBoundSecretThroughAChain(t *testing.T) {
	r, _, part, cfg := rvGolden(t)
	r.Set(cfg, "mid", rvStr("x"))
	rvBind(r, cfg, "bind_code", "code", "h:"+cfg, "mid")
	rvBind(r, cfg, "bind_mid", "mid", "h:"+part, "door")
	rvBoth(t, r)
}

func TestBoundSecretInAStructField(t *testing.T) {
	r, _, part, cfg := rvGolden(t)
	r.Station.Do(func(st *boxstation.Station) {
		n := st.ByHandle(part)
		n.Children = append(n.Children, &boxstation.Node{Name: "cred", Type: "kitBench:Cred",
			Children: []*boxstation.Node{{Name: "key", Type: "baja:Password", Value: "x"}}})
	})
	rvBind(r, cfg, "bind_code", "code", "h:"+part, "cred/key")
	rvBoth(t, r)
}

func TestBoundSecretOnAnUntypedFrozenComponent(t *testing.T) {
	r, _, part, cfg := rvGolden(t)
	sub := r.Add(part, "ext", "baja:Component").Handle
	r.Station.SetRegistry(map[string]any{
		"kitBench:Dev": map[string]any{"p": "baja:Component", "c": []any{
			dfxProp("ext", map[string]any{"nm": "p", "t": "kitBench:Door", "d": "ext", "v": ""})}},
		"kitBench:Door": map[string]any{"p": "baja:Component", "c": []any{
			dfxProp("door", map[string]any{"nm": "p", "t": "baja:Password", "d": "Door", "v": ""})}},
		"baja:Component": map[string]any{}})
	r.Station.Do(func(st *boxstation.Station) {
		st.ByHandle(part).Type = "kitBench:Dev"
		st.ByHandle(sub).Type = ""
	})
	rvBind(r, cfg, "bind_code", "code", "h:"+sub, "door")
	rvBoth(t, r)
}

func TestBoundSecretBySlotOrdBelowTheSearchDepth(t *testing.T) {
	r, golden, _, cfg := rvGolden(t)
	h, path := golden, Folder+"/Golden"
	for i := 0; i < 7; i++ {
		h, path = r.Add(h, "d", "baja:Component").Handle, path+"/d"
	}
	r.Set(h, "door", map[string]any{"nm": "p", "t": "baja:Password", "v": "x"})
	rvBind(r, cfg, "bind_code", "code", path, "door")
	rvNoLeak(t, r, "n4_set_slot", rvSet(Folder+"/Golden/templateConfig", "code"))
}

// copy/replicate judge a target they cannot find by the slot's name only.
func TestCopyOfAnUnfoundTarget(t *testing.T) {
	t.Run("outside the instance", func(t *testing.T) {
		r, _, _, cfg := rvGolden(t)
		o := r.Add("3", "Other", "baja:Component")
		r.Set(o.Handle, "door", map[string]any{"nm": "p", "t": "baja:Password", "v": "x"})
		rvBind(r, cfg, "bind_code", "code", "station:|slot:/Folder/Other", "door")
		rvNoLeak(t, r, "n4_copy_component", rvCopy("Golden"))
	})
	t.Run("slot ORD stale after a rename", func(t *testing.T) {
		r, _, _, cfg := rvGolden(t)
		rvBind(r, cfg, "bind_code", "code", Folder+"/Golden/Part", "door")
		r.Srv.RunWrite("n4_rename_component", Args{"items": []any{map[string]any{"parent_ord": Folder,
			"name": "Golden", "new_name": "Golden9"}}})
		rvNoLeak(t, r, "n4_copy_component", rvCopy("Golden9"))
	})
}

func TestRenameJournalsNoDigestOfABoundSecret(t *testing.T) {
	r, _, part, cfg := rvGolden(t)
	rvBind(r, cfg, "bind_code", "code", "h:"+part, "door")
	r.Srv.RunWrite("n4_rename_component", Args{"items": []any{map[string]any{
		"parent_ord": Folder + "/Golden/templateConfig", "name": "code", "new_name": "heading"}}})
	// sha256 of {"s":[],"t":"baja:String","v":"FAKE-code"}
	if strings.Contains(jsonText(r.Lines("journal.jsonl")), "bf02e9d34e8ffb317bee4092b4b08c9fd3aee325cc09a37c6893ad2cae5cff17") {
		t.Error("the journal holds an unsalted digest of the bound password")
	}
}

// Any binding of a config slot counts, not only the first the station follows.
func TestBoundSecretBySecondBinding(t *testing.T) {
	r, _, part, cfg := rvGolden(t)
	r.Set(part, "title", rvStr("x"))
	rvBind(r, cfg, "bind_title", "code", "h:"+part, "title")
	rvBind(r, cfg, "bind_door", "code", "h:"+part, "door")
	rvBoth(t, r)
	rvNoLeak(t, r, "n4_apply", Args{"parent_ord": Folder, "golden": "Golden",
		"rows": []any{map[string]any{"name": "Copy1", "configs": map[string]any{"code": "FAKE-newpw"}}}})
}

// A chain that loops ends, and a loop or a #Name binding makes no secret.
func TestABoundConfigInALoopOrNamingAComponentStaysPlain(t *testing.T) {
	r, _, part, cfg := rvGolden(t)
	r.Set(cfg, "code", rvStr("Room-1"))
	r.Set(cfg, "mid", rvStr("x"))
	rvBind(r, cfg, "bind_code", "code", "h:"+cfg, "mid")
	rvBind(r, cfg, "bind_mid", "mid", "h:"+cfg, "code")
	rvBind(r, cfg, "bind_name", "code", "h:"+part, "#Name")
	if got := jsonText(r.Srv.Dry("n4_copy_component", rvCopy("Golden"))); !strings.Contains(got, "Room-1") {
		t.Errorf("plan = %s", got)
	}
}

// A target may name a config slot from the component that holds the templateConfig.
func TestBoundSecretThroughAChainByARelativePath(t *testing.T) {
	r, golden, part, cfg := rvGolden(t)
	r.Set(cfg, "mid", rvStr("x"))
	rvBind(r, cfg, "bind_code", "code", "h:"+golden, "templateConfig/mid")
	rvBind(r, cfg, "bind_mid", "mid", "h:"+part, "door")
	rvBoth(t, r)
}
