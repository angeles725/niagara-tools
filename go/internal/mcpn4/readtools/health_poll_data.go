package readtools

// What n4_station_health poll=true reads and says (data only). Slot facts, from the decompiled
// driver-rt and bacnet-rt sources (niagara-research block 1474 §1474.2 row 17):
//   - BPollScheduler (driver-rt javax/baja/driver/util/BPollScheduler.java:325-692): fastRate,
//     normalRate and slowRate are BRelTime (defaults 1 s, 5 s, 30 s); statisticsStart is a
//     BAbsTime; busyTime, averagePoll, totalPolls and the three cycle times are Strings that read
//     "-" until the scheduler has polled. updateStats (:1040-1071) writes busyTime as
//     "<n>% (<polling time>/<uptime>)" and a cycle time as "average = <n>ms".
//   - BBacnetPoll (bacnet-rt com/tridium/bacnet/stack/BBacnetPoll.java:170-187) has the same
//     slots, but is not a BPollScheduler: a driver:PollScheduler select does not return it.
// Read on a 4.15.6.20 station (#1188): the column names are the slot names, a scheduler that has not
// polled answers busyTime " -" and every cycle time "average = 1009ms" whatever its rate, because an empty
// bucket counts one cycle per second (updateStats :1040-1071, toCycle). The count of a bucket is the text
// "current=<n> average=<m>" (toCount): a cycle time means something only when current is above 0.

// pollSources are the two types the poll selects read from, each with the columns below.
var pollSources = []string{"driver:PollScheduler", "bacnet:BacnetPoll"}

// pollSelect is the select of one poll source.
const pollSelect = "select slotPath, busyTime, averagePoll, totalPolls, fastCycleTime, normalCycleTime, " +
	"slowCycleTime, fastRate, normalRate, slowRate, statisticsStart, fastCount, normalCount, slowCount from "

// pollColumns are the columns of a poll select by position.
var pollColumns = []string{"Slot Path", "Busy", "Average", "Total", "FastCycle", "NormalCycle", "SlowCycle",
	"FastRate", "NormalRate", "SlowRate", "Start", "FastCount", "NormalCount", "SlowCount"}

// pollGroups are the three rate groups, with their cycle, rate and count column.
var pollGroups = []struct{ name, cycle, rate, count string }{
	{"fast", "FastCycle", "FastRate", "FastCount"}, {"normal", "NormalCycle", "NormalRate", "NormalCount"},
	{"slow", "SlowCycle", "SlowRate", "SlowCount"}}

// pollBusyLimit is the busy percent from which poll warns: the Drivers guide's 75 %.
const pollBusyLimit = 75

// The words of poll, from the Drivers guide "How busy is too busy?—Poll rate tuning"
// (BusyTimeHowBusyIsTooBusyN4Drivers-0BED6E7E).
const (
	pollNeedsDrivers = "poll=true needs drivers=true: the statistics extend the drivers section"
	pollBusyWarning  = "busy time %d%% is 75%% or more: the Drivers guide says \"If poll cycle times do change noticeably during normal operations, you may need to adjust the poll rates such that a steady-state busy time is below 75%%.\" (and \"A poll service with a busy time near 100%% does not necessarily indicate a problem\")"
	pollCycleWarning = "%s cycle time %sms is longer than its rate %sms: the Drivers guide says \"If a group’s actual poll cycle time is longer than the configured time, the objects in the poll list are being polled as quickly as the driver can.\""
	pollNone         = "the station lists no poll scheduler (driver:PollScheduler or bacnet:BacnetPoll) below this network"
	pollQueryFailed  = "the %s select failed (%s)"
)
