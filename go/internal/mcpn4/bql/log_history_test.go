package bql

import (
	"strings"
	"testing"
)

func TestLogNameWhereAcceptsALoggerNameAndNothingElse(t *testing.T) {
	for _, name := range []string{"platmstp", "sys.engine", "bacnet.link.mstp1", "a:b-c_d"} {
		if got, err := LogNameWhere(name); err != nil || got != "logName = '"+name+"'" {
			t.Errorf("%q: %q, %v", name, got, err)
		}
	}
	for _, name := range []string{"", "a b", "a'b", "a|b", "a*", "a$20", "a\nb", "ñ", strings.Repeat("a", MaxLogNameLength+1)} {
		if got, err := LogNameWhere(name); err == nil || got != "" {
			t.Errorf("%q accepted: %q", name, got)
		}
	}
}
