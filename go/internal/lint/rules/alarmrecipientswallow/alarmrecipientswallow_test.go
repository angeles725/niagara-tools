package alarmrecipientswallow

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/lint/rules/golden"
)

// TestGolden: one case per testdata/*.txt (issue #1238). An empty or comment-only catch in handleAlarm, sendAlarm or
// doRouteAlarm of a class that extends BAlarmRecipient, BAlarmDeviceExt or BRecoverableRecipient (or a same-file
// subclass of one) is a FAIL row at the catch; a catch that logs and sets a slot, an empty catch in another method or
// in a class that is not a recipient, and a recipient in a comment are clean; test source is not read; usage and the
// empty root.
func TestGolden(t *testing.T) { golden.Run(t, Spec(), 5) }
