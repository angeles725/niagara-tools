package blackbox

// A client line over the limit is not read: it gets an error and the session goes on (#1820).

import (
	"strings"
	"testing"
)

func TestARequestLineOverTheLimitIsRefusedAndTheSessionGoesOn(t *testing.T) {
	t.Parallel()
	const limit = 4 << 20
	r := NewRig(t, nil)
	ping := func(size int) string {
		line := RPC("ping", Args{"pad": ""}, 7)
		return strings.Replace(line, `"pad":""`, `"pad":"`+strings.Repeat("a", size-len(line))+`"`, 1)
	}
	if reply, _, err := r.Srv.Exchange(ping(limit)); err != nil || !strings.Contains(reply, `"result"`) {
		t.Fatalf("a line of the limit: %v %.200s", err, reply)
	}
	reply, _, err := r.Srv.Exchange(ping(limit + 1))
	if err != nil || !strings.Contains(reply, "-32600") || !strings.Contains(reply, "4194304 bytes") {
		t.Fatalf("a longer line: %v %.200s", err, reply)
	}
	if reply, _, err = r.Srv.Exchange(ping(100)); err != nil || !strings.Contains(reply, `"result"`) {
		t.Fatalf("after it: %v %.200s", err, reply)
	}
}
