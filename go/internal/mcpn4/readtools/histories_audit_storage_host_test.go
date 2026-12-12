package readtools_test

// The host side of the storage head-room (#1191): the JACE-9000 total against the vendor limit.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

func TestHistoriesAuditShowsTheJace9000TotalAgainstTheVendorLimit(t *testing.T) {
	s := storageRig(t, true, "JACE-9000", stExt("a", "NumericIntervalHistoryExt", "/F/a", "1:8640", "false:900000", "-"))
	out := auditReply(t, s)
	got := pyjson.Repr(sub(out, "storage", "vendor_limit"))
	want := "{'model': 'JACE-9000', 'recommended_histories': 10000, 'recommended_capacity': 8640, " +
		"'recommended_bytes': 1081600000, 'estimated_histories': 1, 'estimated_bytes': 108160, " +
		"'fraction_of_recommended_bytes': 0.0001, 'note': \"the vendor's recommended limit for a JACE-9000 (10 000 histories of " +
		"8 640 records, about 1.0 GiB of its eMMC), not a licence or a hardware limit; free flash and write endurance are not read\"}"
	if got != want {
		t.Errorf("vendor_limit\n got %s\nwant %s", got, want)
	}
}

func TestHistoriesAuditHasNoVendorLimitOnAnotherOrUnreadModel(t *testing.T) {
	row := stExt("a", "NumericIntervalHistoryExt", "/F/a", "1:500", "false:900000", "-")
	out := auditReply(t, storageRig(t, true, "JACE-8000", row))
	if v, ok := storageOf(t, out).Get("vendor_limit"); !ok || v != nil || sub(out, "storage", "host_model") != "JACE-8000" {
		t.Errorf("JACE-8000: %s", pyjson.Repr(sub(out, "storage")))
	}
	out = auditReply(t, storageRig(t, true, "", row))
	if v, _ := storageOf(t, out).Get("vendor_limit"); v != nil || sub(out, "storage", "host_model") != nil ||
		!strings.Contains(sub(out, "storage", "host_note").(string), "model") {
		t.Errorf("model not read: %s", pyjson.Repr(sub(out, "storage")))
	}
}
