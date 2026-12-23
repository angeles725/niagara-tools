package writeops_test

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// refusesSecret fails unless err refuses a secret without repeating the made-up FAKE- value.
func refusesSecret(t *testing.T, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "FAKE-") {
		t.Errorf("err = %v, want a secret refusal without the value", err)
	}
}

func TestDeployTemplateWritesNoSecretSetting(t *testing.T) {
	path := tplFile(t, nil, []string{`<p n="location" t="b:String" v=""/>`, `<p n="location" t="b:Password" v=""/>`})
	args := deployArgs(path, "settings", obj("Setpoint", pyjson.IntLiteral("68"), "Location", "FAKE-template"))
	_, err := writeops.DeployTemplate.Plan(tplClient(tplTypes()), args)
	refusesSecret(t, err)
}

// The golden's secrets, marked as a load marks them, are copied to no row and named for the reply.
func TestApplyLeavesSecretSlotsOutAndNamesThem(t *testing.T) {
	tree := apGolden().tree()
	for node, leaf := range map[string]string{"Pt": "password", "templateConfig": "pin"} {
		n := apKid(tree, node)
		secret := apLeaf(leaf, "baja:Password", box.Masked)
		secret.Set(box.HiddenKey, true)
		n.Set("s", append(get(n, "s").([]any), secret))
	}
	p, err := writeops.Apply.Plan(apStationOf(tree, apKid(tree, "Pt")), apArgs(apRow("R1")))
	if err != nil {
		t.Fatal(err)
	}
	ops, _ := pyjson.Marshal(p.Ops, pyjson.Canonical)
	if _, held := box.Recorded(p.Ops); len(held) > 0 || strings.Contains(string(ops), box.Masked) {
		t.Errorf("the ops hold %v: %s", held, ops)
	}
	left, _ := pyjson.Marshal(p.LeftOut, pyjson.Canonical)
	for _, want := range []string{"Pt/password", "templateConfig/pin"} {
		if !strings.Contains(string(left), want) {
			t.Errorf("left out %s, want %s", left, want)
		}
	}
}

// A deploy leaves the template's secrets out and says so; a text of three stars is ordinary.
func TestDeployTemplateLeavesSecretSlotsOutAndNamesThem(t *testing.T) {
	bog := tplSource(t, "template.bog")
	i := strings.Index(bog, `n="location"`)
	start := strings.LastIndex(bog[:i], "<p ")
	line := bog[start : start+strings.Index(bog[start:], ">")+1]
	types := tplTypes()
	types.Set("baja:StatusString", obj("c", []any{obj("st", "p", "n", "value", "v", obj("nm", "p", "t", "baja:String", "v", ""))}))
	for name, c := range map[string]struct{ extra, left string }{
		"status password": {`<p n="statusPassword" t="b:StatusString"><p n="value" t="b:String" v="FAKE-t3"/></p>`,
			"statusPassword/value"},
		"devicepassword":  {`<p n="devicepassword" t="b:String" v="FAKE-t4"/>`, "devicepassword"},
		"three star text": {`<p n="banner" t="b:String" v="***"/>`, ""},
	} {
		p, err := writeops.DeployTemplate.Plan(tplClient(types), deployArgs(tplFile(t, nil, []string{line, c.extra + line})))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		ops, _ := pyjson.Marshal(p.Ops, pyjson.Canonical)
		if strings.Contains(string(ops), "FAKE-") {
			t.Errorf("%s: the value is in the ops", name)
		}
		if _, held := box.Recorded(p.Ops); len(held) > 0 {
			t.Errorf("%s: the whole deploy is refused for %v", name, held)
		}
		left, _ := pyjson.Marshal(p.LeftOut, pyjson.Canonical)
		if !strings.Contains(string(left), c.left) || c.left == "" && len(p.LeftOut) != 0 {
			t.Errorf("%s: left out %s", name, left)
		}
	}
}
