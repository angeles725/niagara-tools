package readtools

// What n4_station_health engine=true reads and says (data only). Two spy pages of the engine
// manager (4.14.0.162 sources, niagara-research block 1474 §1474.2 rows 11 to 15; EngineManager
// .java: SummaryPage :658-716, HogsPage :580-625, ResetHogsPage and ResetPeakScanTime, which are
// never requested). UNVERIFIED on a station: the layout of the summary page is read from the
// decompiled source (the README's question table has it as not read on a station). The hogs page
// at sysManagers/engineManager/hogs was fetched on 4.14.0.162 (README, row 5 of the spy pages by
// question), but its table layout here is the source's too; gap B1474-G8 closes with a lab read of
// both pages through n4_spy_page, and the fixtures should then become captures.

const (
	engineArg     = "engine"
	engineTopArg  = "top"
	engineSummary = "sysManagers/engineManager"
	engineHogs    = engineSummary + "/hogs"
	engineSource  = "spy:/" + engineSummary
	engineHogsSrc = "spy:/" + engineHogs
	engineTopMax  = 100 // the hogs page lists at most 100 rows (HogsPage, ix < 100)
	engineTopDef  = 10
)

// The rows of the summary page, by the name cell. A queue row is "Queue" under the title of its
// timer queue; the async action queue row is the link "Async ActionQueue".
const (
	engSteadyRow    = "atSteadyState"
	engCountRow     = "scanCount"
	engAverageRow   = "averageTime/scan"
	engLast10Row    = "averageTimeLast10Scan"
	engPeakRow      = "engine.scan.peak[0]"
	engInterRow     = "engine.scan.peakInterscan[0]"
	engActionsRow   = "Async ActionQueue"
	engQueueRow     = "Queue"
	engHogsRank     = "Rank"
	engHogsComp     = "Component"
	engHogsType     = "Type"
	engHogsTotal    = "Total Time"
	engHogsCount    = "Total Count"
	engHogsAvg      = "Avg time"
	engNoPeakTicks  = -1 // EngineStats(-1, END_OF_TIME): no peak recorded since start or reset
	engNoRow        = "no row %q on the page"
	engNeedsEngine  = "top needs engine=true: it limits the engine hogs"
	engTopRange     = "top must be 1 to %d, got %d"
	engNoRows       = "the page %s holds none of the engine manager's rows (scanCount, averageTime/scan, the queue rows): it is not the summary page of 4.14 or 4.15"
	engNoHogsTable  = "the page %s holds no Engine Hogs table (Rank, Component, Type, Total Time, Total Count, Avg time columns)"
	engNotNumber    = "the row %q reads %q, not a number of milliseconds"
	engNoPeak       = "no peak recorded yet: the station keeps peaks only at steady state, and the list starts empty after a start or a reset"
	engBadPeak      = "the row %q reads %q, not \"<n>ms [<span>] @ <time>\""
	engBadQueue     = "the row %q reads %q, not \"<size> (Peak <n>)\""
	engNotBool      = "the row %q reads %q, not true or false"
	engNotInt       = "the row %q reads %q, not a whole number"
	engHogsCut      = "the hogs page was cut (%s): rows may be missing"
	engUnreadCells  = "unreadable cell(s), left null: %s"
	engHogsNoteText = "cumulative since the last reset or station start, not a rate: a component with a large total may have run for a long time rather than slowly (the engine has no per-call limit); the page lists at most 100 rows. The reset links of the pages are never followed."
	engineNoteText  = "no source gives a threshold for scan time, interscan time or queue size, so no warning is raised from these figures. Peaks are recorded only at steady state and since the last start or reset; read a trend by calling again later. The pages need a user allowed to read spy pages (a super user); the summary page's layout is read from the 4.14 source and not yet checked on a station."
)
