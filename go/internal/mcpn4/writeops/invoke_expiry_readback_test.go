package writeops_test

import (
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

const noteText = "the station's audit record keeps the duration as sent (permanent for 0) and the automatic release at expiry writes no audit record"

var readNow = time.Date(2026, 11, 30, 10, 53, 45, 0, time.UTC)

// at is the BAbsTime text of readNow plus d, as the station writes it.
func at(d time.Duration) string { return readNow.Add(d).Format("2006-01-02T15:04:05.000-07:00") }

// expiryRead plans action against a point with the given limit facets, then reads it back with out as
// outNodes gives it and overrideExpiration expires ("" = the slot is absent, i.e. null).
func expiryRead(t *testing.T, facets, action, value, status, expires string, extra ...any) (*pyjson.Object, string) {
	t.Helper()
	defer writeops.SetStateReadWait(0)()
	defer writeops.SetStateNow(func() time.Time { return readNow })()
	args := obj("ord", boolWritable, "action", action)
	for i := 0; i < len(extra); i += 2 {
		args.Set(extra[i].(string), extra[i+1])
	}
	p, err := writeops.InvokeAction.Plan(durationClient(facets, true, ""), args)
	if err != nil {
		t.Fatal(err)
	}
	n := outNodes("control:BooleanWritable", "baja:StatusBoolean", value, status)
	if expires != "" {
		n.Set("overrideExpiration", obj("t", "baja:AbsTime", "v", expires))
	}
	c := &loads{nodes: obj(boolWritable, n)}
	_, _, observed, verdict, err := writeops.InvokeAction.Readback(c, args, p, []any{"reply"}, p.Inverse)
	if err != nil {
		t.Fatal(err)
	}
	o, _ := observed.(*pyjson.Object)
	return o, verdict
}

func TestOverrideReadBackChecksTheExpirationAgainstTheEffectiveDuration(t *testing.T) {
	for _, tc := range []struct {
		name, facets, action, value, status, expires string
		extra                                        []any
		verdict, observed                            string
	}{
		{"60 s limit, request 0, expires in 60 s", "maxOverrideDuration=r:60000", "active", "true", atLevel8, at(60 * time.Second), nil,
			"verified", `{"value": true, "level": 8, "effective_duration": 60000, "expires": "` + at(60*time.Second) + `", "audit_note": "` + noteText + `"}`},
		{"within a few seconds of it", "maxOverrideDuration=r:60000", "inactive", "false", atLevel8, at(63 * time.Second), nil, "verified", ""},
		{"expires in 10 minutes, 60 s expected", "maxOverrideDuration=r:60000", "active", "true", atLevel8, at(10 * time.Minute), nil, "mismatch", ""},
		{"no expiration, 60 s expected", "maxOverrideDuration=r:60000", "active", "true", atLevel8, "", nil,
			"mismatch", `{"value": true, "level": 8, "effective_duration": 60000, "expires": null, "audit_note": "` + noteText + `"}`},
		{"the request within the limit", "maxOverrideDuration=r:60000", "active", "true", atLevel8, at(30 * time.Second),
			[]any{"duration_ms", pyjson.IntLiteral("30000")}, "verified", ""},
		{"permanent, no expiration", "", "active", "true", atLevel8, "", nil,
			"verified", `{"value": true, "level": 8, "effective_duration": 0, "expires": null, "audit_note": "` + noteText + `"}`},
		{"permanent expected, an expiration is set", "", "active", "true", atLevel8, at(60 * time.Second), nil, "mismatch", ""},
		{"value differs", "maxOverrideDuration=r:60000", "active", "false", atLevel8, at(60 * time.Second), nil, "mismatch", ""},
		{"level differs", "maxOverrideDuration=r:60000", "active", "true", atFallback, at(60 * time.Second), nil, "mismatch", ""},
		{"expiration not a time", "maxOverrideDuration=r:60000", "active", "true", atLevel8, "soon", nil, "unverified", ""},
		{"auto: relinquished, no expiration", "", "auto", "true", atFallback, "", nil,
			"verified", `{"value": true, "level": "def", "expires": null}`},
		{"auto: expiration still set", "", "auto", "true", atFallback, at(60 * time.Second), nil, "mismatch", ""},
		{"auto: still at level 8", "", "auto", "true", atLevel8, "", nil, "mismatch", ""},
	} {
		o, verdict := expiryRead(t, tc.facets, tc.action, tc.value, tc.status, tc.expires, tc.extra...)
		if verdict != tc.verdict {
			t.Errorf("%s: verdict %s, want %s (%s)", tc.name, verdict, tc.verdict, js(t, o))
		}
		if tc.observed != "" && js(t, o) != tc.observed {
			t.Errorf("%s: observed\n got  %s\n want %s", tc.name, js(t, o), tc.observed)
		}
	}
}

// The limit cannot be read at the dry run: the effective duration is unknown (null), so the read-back
// judges out alone and does not claim the expiration agrees.
func TestOverrideReadBackWithAnUnknownLimitReportsNullEffectiveDuration(t *testing.T) {
	defer writeops.SetStateReadWait(0)()
	defer writeops.SetStateNow(func() time.Time { return readNow })()
	args := obj("ord", boolWritable, "action", "active")
	c := &loads{nodes: obj(boolWritable, obj("", obj("h", "5", "t", "control:BooleanWritable")))}
	p, err := writeops.InvokeAction.Plan(c, args)
	if err != nil {
		t.Fatal(err)
	}
	n := outNodes("control:BooleanWritable", "baja:StatusBoolean", "true", atLevel8)
	n.Set("overrideExpiration", obj("t", "baja:AbsTime", "v", at(60*time.Second)))
	c.nodes = obj(boolWritable, n)
	_, _, observed, verdict, _ := writeops.InvokeAction.Readback(c, args, p, []any{"reply"}, p.Inverse)
	want := `{"value": true, "level": 8, "effective_duration": null, "expires": "` + at(60*time.Second) + `", "audit_note": "` + noteText + `"}`
	if verdict != "verified" || js(t, observed) != want {
		t.Errorf("verdict %s, observed %s", verdict, js(t, observed))
	}
}

// The reply says once that the station's audit record keeps the argument as sent and that the
// automatic release writes none.
func TestOverrideReadBackCarriesTheAuditNote(t *testing.T) {
	o, _ := expiryRead(t, "maxOverrideDuration=r:60000", "active", "true", atLevel8, at(60*time.Second))
	note, _ := o.Get("audit_note")
	s, _ := note.(string)
	if s == "" || !strings.Contains(s, "as sent") || !strings.Contains(s, "no audit record") {
		t.Errorf("audit_note = %q", s)
	}
	o, _ = expiryRead(t, "", "auto", "true", atFallback, "")
	if _, has := o.Get("audit_note"); has {
		t.Errorf("auto carries the override audit note: %s", js(t, o))
	}
}
