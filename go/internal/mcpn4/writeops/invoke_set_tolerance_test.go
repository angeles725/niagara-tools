package writeops_test

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// `set` writes the fallback of a numeric writable; a station that keeps it in a float32 reads 21.1 back as 21.100000381.
func TestSetFallbackReadBackToleratesFloat32(t *testing.T) {
	for _, tc := range []struct{ name, read, verdict string }{
		{"float32 widening", "21.100000381", "verified"},
		{"exact", "21.1", "verified"},
		{"another value", "21.2", "mismatch"},
	} {
		args := obj("ord", boolWritable, "action", "set", "arg", pyjson.FloatNumber(21.1), "arg_type", "baja:Double")
		c := &loads{nodes: obj(boolWritable, obj("", obj("h", "5", "t", "control:NumericWritable"),
			"fallback", obj("t", "baja:StatusNumeric"), "fallback/value", obj("v", "3.5"), "fallback/status", obj("v", "0")))}
		p, err := writeops.InvokeAction.Plan(c, args)
		if err != nil {
			t.Fatalf("%s: plan: %v", tc.name, err)
		}
		c.nodes = obj(boolWritable, obj("", obj("h", "5", "t", "control:NumericWritable"),
			"fallback", obj("t", "baja:StatusNumeric"), "fallback/value", obj("v", tc.read), "fallback/status", obj("v", "0")))
		_, _, _, verdict, err := writeops.InvokeAction.Readback(c, args, p, []any{"reply"}, p.Inverse)
		if err != nil || verdict != tc.verdict {
			t.Errorf("%s: verdict %q, err %v, want %q", tc.name, verdict, err, tc.verdict)
		}
	}
}
