package readtools

// What the counters option of n4_mstp_report reads and says (data only). The Tokens component is a
// child of the MS/TP port; receivedTokens (a rate) and generatedTokens are real slots, every other
// counter is a hidden slot named by its key in lower case without spaces, present only after
// parseAllMetrics is true (BTokens, 4.14.0.162). The groups and their meanings are from Niagara's own
// help page of the Tokens component, not from code and not from a measurement: no threshold is sourced.

const (
	tokensParseSlot = "parseAllMetrics"
	tokensRecv      = "receivedTokens"
	tokensGen       = "generatedTokens"
	tokensUsage     = "t_usage_" // the usage distribution: t_usage_85_plus, t_usage_35_85ms, ...

	classQuiet   = "no_traffic_heard"
	classNoisy   = "noisy"
	classSlow    = "slow_device"
	classRing    = "ring_unstable"
	classHost    = "host_queue"
	classNone    = "nothing_rising"
	classNotMeas = "not_measured"
)

// tokenGroup is one symptom group: the counters it reads and what a rise of them says.
type tokenGroup struct {
	class, meaning string
	counters       []string
}

// tokenGroups are the rate groups in the order of the help page's table (priority order).
var tokenGroups = []tokenGroup{
	{classNoisy, "frames are damaged on the wire or the host cannot keep up (noise, termination)",
		[]string{"badheadercrc", "baddatacrc16", "baddatacrc32", "invalidframes", "serrxframingerr", "ringbufoverflow"}},
	{classSlow, "a device did not answer a token pass inside the 20 ms usage timeout",
		[]string{"t_usage_85_plus", "t_usage_35_85ms"}},
	{classRing, "the ring keeps rebuilding: the polled and next station change together with token retries",
		[]string{"pollstation", "nextstation", "retrytokencnt"}},
	{classHost, "the host cannot feed the coprocessor",
		[]string{"apptxq_overflow", "txmsgbufferfull", "ioerrorgetavail"}},
}

// tokenSnapshots are the counters read besides the groups: the sole-master state and the traffic.
var tokenSnapshots = []string{"solemaster", "validframes", "rxbytestotal", "declaresolemaster", "unexpectedframes",
	"unwantedframes", "tokencount", "maxmaster", "maxinfoframes", "macaddress"}

const (
	tokensLabel      = "inferred from the Tokens help page: a lead, not a measurement; no threshold is sourced"
	tokensLagNote    = "each reading is one update interval old (the Tokens component refreshes every Update Interval, default 30 s, floor 1 s)"
	tokensEnableNote = "enable Parse All Metrics to see the rest (a write)"
	tokensAddAdvice  = "no Tokens child on this port: add one for a baseline (a bacnetUtil:Tokens component under the port); " +
		"until then no counter is read"
	tokensNeedWindow = "rates need window_s above 0 (two readings): counters that only hold a value do not say whether they rise"
)
