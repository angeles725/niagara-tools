package readtools

import (
	"sort"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The verdict of n4_restart_readiness: a closed list, each with a sentence that says what the restart does with
// the code lines it rests on, and always "from configuration and code reading, not measured". A verdict is never
// given from a table the station did not answer.

const (
	rdyNotMeasured = " (from configuration and code reading, not measured; block 1481, Niagara 4.14.0.162)"
	rdyNotCovered  = "driver not covered"

	vStartWrite      = "start-write"
	vUpWrite         = "up-write-after-ping"
	vNoWrite         = "no-write-until-change"
	vNothingNull     = "nothing-null"
	vNrioZero        = "nrio-zero-image"
	rdyKeyNoVerdict  = "no_verdict"
	rdyKeyNotCovered = "not_covered"
)

var rdyTexts = map[string]string{
	vStartWrite: "Write On Start is true and its device was saved up: a write is scheduled 5 s after steady state, nothing is written " +
		"before it (BTuningPolicy.java:177; Tuning.java:201-217, :725, :583-586)",
	vUpWrite: "its device was saved down, so the start write does not apply: Write On Up sends the value after the first good ping " +
		"(BDevice.java:202, :380; BPingHealth.java:96; BTuningPolicy.java:206)",
	vNoWrite: "no write flag applies to its state at the start (or it is a NiagaraNetwork point): nothing is sent until the value changes",
	vNothingNull: "its saved inputs and its Fallback are null, so a start write sends nothing on Modbus (BBasicProxyExt.java:98-103) and " +
		"releases slot 16 on a prioritized BACnet object, unless a link or a schedule gives an input a value",
	vNrioZero: "its saved inputs and its Fallback are null: the NRIO write is skipped at run time (BNrio16WriteProxyExt.java:216-221) and the " +
		"output image starts at 0 and is forced out at steady state plus 30 s, so the output can go OFF or 0 V (BNrio16Module.java:906-907, :915; " +
		"BNrioNetwork.java:1497-1511; inferred, gap B1481-G4)",
}

// judgePoints sets the verdict of each point; one whose inputs were not all read has none and says why.
func (r *rdyRun) judgePoints() {
	sort.SliceStable(r.points, func(i, j int) bool { return r.points[i].path < r.points[j].path })
	for _, p := range r.points {
		p.verdict, p.note = r.verdictOf(p)
		if p.verdict != "" {
			p.text = rdyTexts[p.verdict] + rdyNotMeasured
		}
	}
}

func (r *rdyRun) verdictOf(p *rdyPoint) (string, string) {
	nullOut := p.fallbackNull && p.in1 == nil && p.in8 == nil
	switch {
	case p.driver == "":
		return "", rdyNotCovered
	case r.reasons[rdyPointsT] != "" || r.reasons[rdyNetworks] != "":
		return "", "the points or the networks were not read"
	case p.driver == "niagara":
		return vNoWrite, ""
	case nullOut && p.driver == "nrio": // the image is forced out whatever the write flags say
		return vNrioZero, ""
	case p.policy == nil:
		return "", "the tuning policy " + p.policyName + " was not found among the policies read"
	case p.deviceDown == nil:
		return "", "the saved health of its device was not read"
	}
	flag, yes := p.policy.start, vStartWrite
	if p.deviceDown == true {
		flag, yes = p.policy.up, vUpWrite
	}
	if nullOut && flag == true { // a write happens, and it has nothing to send
		yes = vNothingNull
	}
	return pick(flag, yes, vNoWrite)
}

// pick is yes when flag is true, no when it is false, and no verdict when the station gave none.
func pick(flag any, yes, no string) (string, string) {
	switch flag {
	case true:
		return yes, ""
	case false:
		return no, ""
	}
	return "", "the policy flag was not read"
}

// view is the reply item of a point.
func (p *rdyPoint) view() *pyjson.Object {
	out := obj("ord", "station:|"+p.path, "driver", nilIfEmpty(p.driver), "network", nilIfEmpty(p.network), "device", nilIfEmpty(p.device),
		"policy", nilIfEmpty(p.policyName), "write_on_start", nil, "write_on_up", nil, "write_on_enabled", nil, "max_write_time", nil,
		"device_down", p.deviceDown, "fallback_null", p.fallbackNull, "in1", p.in1, "in8", p.in8, "override_expiration", p.expiry,
		"verdict", nilIfEmpty(p.verdict), "text", nilIfEmpty(p.text), "note", nilIfEmpty(p.note))
	if p.policy != nil {
		out.Set("write_on_start", p.policy.start)
		out.Set("write_on_up", p.policy.up)
		out.Set("write_on_enabled", p.policy.enabled)
		out.Set("max_write_time", p.policy.maxWrite)
	}
	return out
}
