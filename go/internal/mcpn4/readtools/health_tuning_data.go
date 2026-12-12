package readtools

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// What n4_station_health tuning=true reads and says (data only). Slot facts, from the decompiled
// driver-rt sources (niagara-research block 1474 §1474.4 row 9):
//   - BTuningPolicy (driver-rt javax/baja/driver/point/BTuningPolicy.java:112-268): staleTime,
//     minWriteTime and maxWriteTime are BRelTime, default 0; writeOnStart, writeOnUp and
//     writeOnEnabled are booleans, default true.
//   - BProxyExt.tuningPolicyName (BProxyExt.java:273) is the String name of the policy a proxy
//     point uses, default "defaultPolicy".
// The column names are those of the research block; no station was read for them (see the README
// live-check note). The doc: "By default, a driver's Tuning Policy Map contains a single default
// policy" and everything at defaults "can lead to possible issues" (Drivers guide, About tuning
// policies, aTuning).

// tuningSelect reads every tuning policy; the proxy points per policy are counted from the
// points query, which carries the proxy's tuningPolicyName as one more column (tuningPointsQuery
// is the health points select with it), so tuning costs one request.
const (
	tuningSelect      = "select slotPath, staleTime, minWriteTime, maxWriteTime, writeOnStart, writeOnUp, writeOnEnabled from driver:TuningPolicy"
	tuningPointsQuery = "select slotPath, name, type, status.bits, proxyExt.type, proxyExt.tuningPolicyName from control:ControlPoint"
	policyColumn      = "Policy"
)

// tuningColumns are the columns of the policy select by position.
var tuningColumns = []string{"Slot Path", "Stale", "MinWrite", "MaxWrite", "OnStart", "OnUp", "OnEnabled"}

// The findings, as the issue words them, and the notes of tuning.
const (
	findingOnlyDefault = "only the default policy"
	findingStaleZero   = "stale time 0"
	findingWriteStart  = "write on start on every policy"
	tuningNeedsDrivers = "tuning=true needs drivers=true: the audit extends the drivers section"
	tuningNone         = "the station lists no tuning policy (driver:TuningPolicy) below this network"
	tuningFailed       = "the driver:TuningPolicy select failed (%s)"
)

// The options that extend drivers, and the refusal of one without it.
const (
	pollArg   = "poll"
	tuningArg = "tuning"
)

// refuseWithoutDrivers is the error of an option that extends the drivers section asked for
// without drivers=true; it is raised before any request.
func refuseWithoutDrivers(args *pyjson.Object) error {
	if boolArg(args, "drivers", false) {
		return nil
	}
	for _, o := range []struct{ arg, text string }{{deviceDetailArg, detailNeedsDrivers}, {pollArg, pollNeedsDrivers},
		{tuningArg, tuningNeedsDrivers}} {
		if boolArg(args, o.arg, false) {
			return toolError("%s", o.text)
		}
	}
	return nil
}
