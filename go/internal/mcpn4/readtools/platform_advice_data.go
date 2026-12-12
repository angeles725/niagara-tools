package readtools

// What the three vendor-guidance warnings of n4_station_health platform=true say (#1190). The
// figures are the guide's recommendation "to keep an embedded platform's memory usage within"
// them: CPU under 75 % average, heap under 75 % of what is available, free system memory above 7 MB.

const (
	adviceGuide      = "the vendor's guidance for an embedded platform, Niagara IT guide, System Performance Optimization"
	adviceHeapFrac   = 0.75
	adviceCPUPercent = 75.0
	adviceFreeMemKB  = 7 * 1024 // 7 MB, in the KB the station reports
)

// The CPU sampling: the usage slot is a one-second reading (the Resource Manager thread polls
// every second, BPlatform), so one reading proves nothing (the guide: a spike to 100 percent
// settles back). The span from the first reading to the last is bounded for the client's 60 s.
const (
	cpuSamplesDefault = 3
	cpuSamplesMax     = 10
	cpuGapDefault     = 2.0
	cpuGapMin         = 1.0
	cpuGapMax         = 10.0
	cpuSpanMax        = 30.0 // seconds
	cpuSource         = "SystemService currentCpuUsage"
)

const (
	cpuSpanRefused  = "cpu_samples %d x cpu_interval_s %g s spans %g s from the first CPU reading to the last; at most %g s, so the reply comes back inside the client's 60 s request limit: lower cpu_samples or cpu_interval_s, or set cpu_samples 0"
	cpuSamplesRange = "cpu_samples must be 0 to %d, got %d"
	cpuGapRange     = "cpu_interval_s must be %g to %g, got %g"
	cpuSamplingOff  = "CPU sampling is off (cpu_samples 0): no average, no CPU warning"
	cpuOneReading   = "one reading only (cpu_samples 1): a single reading never raises the CPU warning, an average needs at least two"
	cpuFewMeasured  = "fewer than two readings were measured (the CPU usage slot holds -1 until it is measured): no average, no CPU warning"
	cpuSystemFailed = "the system section did not answer: %v"
	cpuLoadFailed   = "a CPU reading could not be loaded: %v"

	heapAdvisory = "heap %s of its maximum used (%d of %d KB) is at or above 75%%: advisory, " +
		"the guide recommends keeping heap under 75%% of what is available (" + adviceGuide + ")"
	freeMemWarning = "free system memory is %d KB, under 7 MB (%d KB) on a controller: " +
		"the guide recommends keeping free system memory above 7 MB (" + adviceGuide + ")"
	cpuWarning = "CPU averaged %s over %d readings %g s apart, at or above 75%%: the guide recommends keeping " +
		"average CPU under 75%% (" + adviceGuide + ")"
)
