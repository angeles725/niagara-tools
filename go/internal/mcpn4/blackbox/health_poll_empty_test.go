package blackbox

// An empty poll bucket reads about 1000 ms whatever its rate (BPollScheduler counts one cycle per second for a bucket
// with nothing in it), so a cycle time is compared with its rate only when the bucket's own count says it holds
// something (#1188). The row is a reply recorded from a 4.15.6.20 station whose Modbus device was down: nothing polled,
// every bucket empty, a 1 s fast rate, and the localized texts of that station.

import (
	"strings"
	"testing"
)

const (
	pollEmptyRow = "slot:/Drivers/ModbusNetwork/pollScheduler, -,0.0ms,0 over 0ms,average = 1009ms,average = 1009ms," +
		"average = 1009ms,1 second,5 seconds,30 seconds,13 dic 2026 23:11 CST,"
	pollEmptyCounts = "current=0 average=0,current=0 average=0,current=0 average=0\n"
)

func TestStationHealthPollDoesNotCompareTheCycleOfAnEmptyBucketWithItsRate(t *testing.T) {
	t.Parallel()
	r, _ := pollRig(t, pollHeader+pollEmptyRow+pollEmptyCounts, pollHeader+pollBacnetOK)
	_, polls := pollOf(t, r, 1)
	if w := pollWarnings(polls[0]); w != "" {
		t.Errorf("an empty bucket warns: %q", w)
	}
	fast := polls[0]["cycles"].(map[string]any)["fast"].(map[string]any)
	if fast["cycle_ms"] != 1009.0 || fast["rate_ms"] != 1000.0 || fast["current_count"] != 0.0 {
		t.Errorf("fast = %v", fast)
	}
}

func TestStationHealthPollComparesTheCycleOfABucketThatHoldsPoints(t *testing.T) {
	t.Parallel()
	counts := "current=3 average=3,current=0 average=0,current=0 average=0\n"
	r, _ := pollRig(t, pollHeader+pollEmptyRow+counts, pollHeader+pollBacnetOK)
	_, polls := pollOf(t, r, 1)
	w := pollWarnings(polls[0])
	if !strings.Contains(w, "fast cycle time 1009ms is longer than its rate 1000ms") || strings.Contains(w, "normal") {
		t.Errorf("warnings = %q", w)
	}
}

func TestStationHealthPollDoesNotWarnForABucketWhoseCountIsNotRead(t *testing.T) {
	t.Parallel()
	for _, counts := range []string{"-,-,-\n", ",,\n"} {
		r, _ := pollRig(t, pollHeader+pollEmptyRow+counts, pollHeader+pollBacnetOK)
		_, polls := pollOf(t, r, 1)
		fast := polls[0]["cycles"].(map[string]any)["fast"].(map[string]any)
		if w := pollWarnings(polls[0]); w != "" || fast["current_count"] != nil {
			t.Errorf("counts %q: warnings %q, count %v", counts, w, fast["current_count"])
		}
	}
}
