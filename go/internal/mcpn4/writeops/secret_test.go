package writeops_test

import (
	"strings"
	"testing"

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

func TestApplyWritesNoSecretConfig(t *testing.T) {
	tree := apGolden().tree()
	label := apKid(apKid(tree, "templateConfig"), "label")
	label.Set("t", "baja:Password")
	_, err := writeops.Apply.Plan(apStationOf(tree, apGolden().pt()), apArgs(apRow("R1", "label", "FAKE-apply")))
	refusesSecret(t, err)
}

func TestDeployTemplateWritesNoSecretSetting(t *testing.T) {
	path := tplFile(t, nil, []string{`<p n="location" t="b:String" v=""/>`, `<p n="location" t="b:Password" v=""/>`})
	args := deployArgs(path, "settings", obj("Setpoint", pyjson.IntLiteral("68"), "Location", "FAKE-template"))
	_, err := writeops.DeployTemplate.Plan(tplClient(tplTypes()), args)
	refusesSecret(t, err)
}
