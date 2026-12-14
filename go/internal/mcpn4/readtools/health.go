package readtools

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_station_health: one reply composed of the reads the server already has (the SystemService
// slots, three status queries, the inventory summary of their rows, the spy metrics page, the
// licence manager page). Each
// section answers or carries its own error; only an authentication failure fails the call, so
// the server latches on it like on any other read.

// failsCall reports whether err must fail the whole call instead of being folded into a section or a note:
// the station refusing the session's credentials (the session latches on it) and a lost station session
// (the server reconnects once and runs the call again, which a folded text would hide, #1536).
func failsCall(err error) bool {
	var be *box.Error
	return errors.As(err, &be) && be.IsAuth() || jsonrpc.SessionLost(err)
}

// callFailure is err when failsCall, else nil: for a read that keeps any other failure as a note.
func callFailure(err error) error {
	if failsCall(err) {
		return err
	}
	return nil
}

// sectionError is err as a section's {error}, or err itself when failsCall says it must fail the whole
// call. The text is what a failed tool would show, scrubbed of the secret.
func (t *Tools) sectionError(err error) (*pyjson.Object, error) {
	if failsCall(err) {
		return nil, err
	}
	return obj("error", t.Ctx.Scrub(jsonrpc.ErrorText(err))), nil
}

// StationHealth is n4_station_health.
func (t *Tools) StationHealth(args *pyjson.Object) (*pyjson.Object, error) {
	base := strArg(args, "base", RootOrd)
	maxRows, timeout := intArg(args, "max_rows", bql.DefaultMaxRows), intArg(args, "timeout_s", 60)
	maxNotOk := intArg(args, "max_not_ok", 50)
	if err := refuseWithoutDrivers(args); err != nil {
		return nil, err
	}
	top, err := engineTop(args)
	if err != nil {
		return nil, err
	}
	platform := boolArg(args, "platform", false)
	samples, gap, err := cpuSamplingArgs(args)
	if platform && err != nil {
		return nil, err
	}
	poll, tuning := boolArg(args, pollArg, false), boolArg(args, tuningArg, false)
	start := t.Ctx.Clock()
	out := pyjson.NewObject()
	depth := systemLoadDepth
	if platform {
		depth = systemPlatformDepth
	}
	system, service, err := t.healthSystemAt(depth)
	if err != nil {
		return nil, err
	}
	out.Set("system", system)
	keyed, rowCount, failed, cut := map[string][]*pyjson.Object{}, 0, []string{}, false
	live := map[string]int{} // what the station holds, by section: only for the whole station
	slot, _ := bql.BaseSlot(base)
	for _, q := range healthQueriesFor(tuning) {
		res, err := t.healthStatus(q, base, maxRows, timeout, maxNotOk)
		if err != nil {
			return nil, err
		}
		if res.rows == nil {
			failed = append(failed, q.section)
		} else if res.liveKnown && slot == "/" {
			live[q.section] = res.live
		}
		keyed[q.section], rowCount, cut = res.rows, rowCount+len(res.rows), cut || res.cut
		out.Set(q.section, res.section)
	}
	out.Set("totals", nil)
	if len(failed) > 0 {
		out.Set("totals_note", fmt.Sprintf(totalsNote, strings.Join(failed, ", ")))
	} else if sum, err := bql.SummarizeInventory(base, keyed["networks"], keyed["devices"], keyed["points"]); err != nil {
		out.Set("totals_note", jsonrpc.ErrorText(err))
	} else {
		totals := lookup(sum, "totals").(*pyjson.Object)
		totals.Set("rows_truncated", cut) // a cut query makes these lower bounds
		out.Set("totals", totals)
	}
	if v, _ := args.Get("drivers"); v == true {
		if len(failed) > 0 {
			out.Set("drivers", nil)
			out.Set("drivers_note", fmt.Sprintf(driversNote, strings.Join(failed, ", ")))
		} else {
			drivers := driversSection(keyed["networks"], keyed["devices"], keyed["points"],
				intArg(args, "max_bad", defaultMaxBad), cut)
			if boolArg(args, deviceDetailArg, false) {
				if err := t.addDeviceDetail(drivers, keyed["devices"], keyed["points"], base, maxRows, timeout); err != nil {
					return nil, err
				}
			}
			if poll {
				if err := t.addPollStatistics(drivers, base, maxRows, timeout); err != nil {
					return nil, err
				}
			}
			if err := t.addTimeouts(drivers, base, maxRows, timeout); err != nil { // after poll: its rates are the ones compared
				return nil, err
			}
			if tuning {
				if err := t.addTuning(drivers, keyed["points"], base, maxRows, timeout); err != nil {
					return nil, err
				}
			}
			out.Set("drivers", drivers)
		}
	}
	capacity, err := t.healthCapacity(timeout, live)
	if err != nil {
		return nil, err
	}
	if capacity.section == nil {
		out.Set("capacity", nil)
	} else {
		out.Set("capacity", capacity.section)
	}
	out.Set("capacity_truncated", capacity.truncated)
	if capacity.note != "" {
		out.Set("capacity_note", capacity.note)
	}
	license, err := t.healthLicense(timeout, system)
	if err != nil {
		return nil, err
	}
	out.Set("license", license)
	if platform {
		section, err := t.healthPlatform(platformArgs{timeout: timeout, warnDays: intArg(args, "expiry_warn_days", platformWarnDays),
			includeModules: boolArg(args, "include_modules", false), service: service, cpuSamples: samples, cpuGap: gap}, system, license)
		if err != nil {
			return nil, err
		}
		out.Set("platform", section)
	}
	if boolArg(args, engineArg, false) {
		section, note, err := t.healthEngine(top, timeout)
		if err != nil {
			return nil, err
		}
		setItem(out, "engine", section, note)
	}
	out.Set("elapsed_ms", int(math.RoundToEven((t.Ctx.Clock()-start)*1000)))
	t.recordRead("n4_station_health", "base", args, rowCount)
	return out, nil
}
