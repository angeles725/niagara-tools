package typeindex

import (
	"strings"
	"testing"
)

// TestAnnotations: the @NiagaraProperty, @NiagaraAction and @NiagaraTopic of Java text, with their attributes as
// strings (a "a" + "b" chain joined, a non-literal value as written) and the byte offset of each; parentheses inside
// a literal do not end it.
func TestAnnotations(t *testing.T) {
	t.Parallel()
	code := `@NiagaraType
@NiagaraProperty(
  name = "a",
  type = "BDouble",
  defaultValue = "BDouble.make(" + "0.5)",
  flags = Flags.SUMMARY | Flags.READONLY
)
@NiagaraAction(name = "go", parameterType = "BInt")
@NiagaraTopic(name = "fired", eventType = "BString")
@NiagaraProperty(name = broken
`
	got := Annotations(code)
	if len(got) != 3 {
		t.Fatalf("annotations = %+v, want 3", got)
	}
	a := got[0]
	want := map[string]string{"name": "a", "type": "BDouble", "defaultValue": "BDouble.make(0.5)",
		"flags": "Flags.SUMMARY | Flags.READONLY"}
	for k, v := range want {
		if a.Attrs[k] != v {
			t.Errorf("attribute %s = %q, want %q", k, a.Attrs[k], v)
		}
	}
	if a.Kind != Property || !strings.HasPrefix(code[a.Offset:], "@NiagaraProperty(") {
		t.Errorf("first = %+v", a)
	}
	if got[1].Kind != Action || got[1].Attrs["parameterType"] != "BInt" {
		t.Errorf("action = %+v", got[1])
	}
	if got[2].Kind != Topic || got[2].Attrs["eventType"] != "BString" {
		t.Errorf("topic = %+v", got[2])
	}
}
