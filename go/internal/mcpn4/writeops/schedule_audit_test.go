package writeops

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

func TestAuditSpecOfAskedOnlyByVerifyAuditTrue(t *testing.T) {
	sess := &session.Session{StationName: "S", User: "admin"}
	for _, args := range []string{`{}`, `{"verify_audit": false}`} {
		o, _ := pyjson.Unmarshal([]byte(args))
		if spec, err := auditSpecOf(o.(*pyjson.Object), sess); spec != nil || err != nil {
			t.Errorf("%s: spec %v, err %v", args, spec, err)
		}
	}
	o, _ := pyjson.Unmarshal([]byte(`{"verify_audit": true, "audit_limit": 7}`))
	spec, err := auditSpecOf(o.(*pyjson.Object), sess)
	if err != nil || spec == nil || spec.limit != 7 || spec.user != "admin" || spec.station != "S" {
		t.Errorf("spec %+v, err %v", spec, err)
	}
}

func TestAuditSpecOfRefusesMalformedArgumentsWhateverTheSchemaDid(t *testing.T) {
	for args, want := range map[string]string{
		`{"verify_audit": "yes"}`:                     "verify_audit: must be true or false",
		`{"verify_audit": true, "audit_limit": 0}`:    "audit_limit: must be a whole number from 1 to 1000",
		`{"verify_audit": true, "audit_limit": 1001}`: "audit_limit: must be a whole number from 1 to 1000",
		`{"verify_audit": true, "audit_limit": 1.5}`:  "audit_limit: must be a whole number from 1 to 1000",
		`{"verify_audit": true, "audit_limit": "x"}`:  "audit_limit: must be a whole number from 1 to 1000",
	} {
		o, _ := pyjson.Unmarshal([]byte(args))
		if _, err := auditSpecOf(o.(*pyjson.Object), nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err %v, want %q", args, err, want)
		}
	}
}
