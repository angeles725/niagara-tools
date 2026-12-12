package writeops_test

import (
	"testing"
)

// A baja:Facets slot is read back by parsed key and value, not by text (#1360): the station keeps an
// integer bound as a double, drops the scale of a unit and may list the keys in another order.
func TestAFacetsReadBackComparesKeysAndValuesNotText(t *testing.T) {
	const scaled = "units=u:cubicFeetPerMinute;cfm;(m^3/s);*4.7194745E-4+0.0;"
	for _, tc := range []struct{ name, sent, stored, want string }{
		{"integer bounds stored as doubles", "min=i:18|max=i:100", "min=d:18.0|max=d:100.0", "verified"},
		{"another key order", "min=i:18|max=i:100", "max=i:100|min=i:18", "verified"},
		{"a long and a float", "min=l:18|max=f:100.0", "min=i:18|max=d:100", "verified"},
		{"a unit that lost its scale", scaled + "|precision=i:1", "units=u:cubicFeetPerMinute|precision=i:1", "verified"},
		{"a unit that lost symbol and dimension", scaled, "units=u:cubicFeetPerMinute;*4.7194745E-4+0.0;", "verified"},
		{"a unit that gained a scale", "units=u:cubicFeetPerMinute", scaled, "verified"},
		{"the same scale spelled otherwise", scaled, "units=u:cubicFeetPerMinute;cfm;(m^3/s);*0.00047194745+0;", "verified"},
		{"the same text", "precision=i:1", "precision=i:1", "verified"},
		{"a changed max", "min=i:18|max=i:100", "min=d:18.0|max=d:90.0", "mismatch"},
		{"another unit", scaled, "units=u:literPerSecond", "mismatch"},
		{"another scale on both sides", scaled, "units=u:cubicFeetPerMinute;cfm;(m^3/s);*0.001+0.0;", "mismatch"},
		{"a key the station dropped", "min=i:18|max=i:100", "min=i:18", "mismatch"},
		{"a key the station added", "min=i:18", "min=i:18|max=i:100", "mismatch"},
		{"a boolean is not a string", "flag=b:true", "flag=s:true", "mismatch"},
		{"an unparseable text is compared as text", "min=i:18|oops", "min=i:18|oops ", "mismatch"},
	} {
		_, _, _, rb := mbPlanAndReadback(t, mbSet("deviceFacets", tc.sent, "baja:Simple"),
			mbNodes("deviceFacets", obj("t", "baja:Facets", "v", tc.stored)))
		if got := rb[3]; got != tc.want {
			t.Errorf("%s: verdict = %v, want %s", tc.name, got, tc.want)
		}
	}
}

// A verified facets read-back reports the text the station holds; a changed key is named under coerced.
func TestAFacetsMismatchNamesTheDifferingKeys(t *testing.T) {
	_, _, _, rb := mbPlanAndReadback(t, mbSet("deviceFacets", "min=i:18|max=i:100|precision=i:1", "baja:Simple"),
		mbNodes("deviceFacets", obj("t", "baja:Facets", "v", "max=d:90.0|min=d:18.0|step=i:2")))
	want := `["min=i:18|max=i:100|precision=i:1", "reply", ` +
		`{"value": "max=d:90.0|min=d:18.0|step=i:2", "coerced": {"max": {"sent": "i:100", "read": "d:90.0"}, ` +
		`"precision": {"sent": "i:1", "read": null}, "step": {"sent": null, "read": "i:2"}}}, "mismatch"]`
	if got := js(t, rb); got != want {
		t.Errorf("readback\n got  %s\n want %s", got, want)
	}
	_, _, _, rb = mbPlanAndReadback(t, mbSet("deviceFacets", "min=i:18", "baja:Simple"),
		mbNodes("deviceFacets", obj("t", "baja:Facets", "v", "min=d:18.0")))
	if got := js(t, rb); got != `["min=i:18", "reply", "min=d:18.0", "verified"]` {
		t.Errorf("verified readback = %s", got)
	}
}
