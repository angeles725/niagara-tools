package readtools

// What the SystemService items of n4_station_health platform=true read and say (#1189). Slot
// names are those of the platform classes (BSystemPlatformService and its Qnx, Npsdk and Win32
// subclasses, 4.14.0.162 sources); the five watchdog and auto-save slots and the filesystem
// slots are read from a 4.15.6.20 station as well, the fault flags and thresholds are not yet.

// The host classes: a controller's service has the fault flags and their thresholds; a
// Supervisor's (Windows, Linux) has none. Neither is told from the type name, only from the slots.
const (
	hostController = "controller"
	hostSupervisor = "supervisor"
)

// controllerFlag is a boolean fault flag of a controller's SystemService, the slots that measure it and
// the slots that hold its threshold, in the order they are shown. A flag with no threshold slot
// cited by the sources has none listed.
type controllerFlag struct {
	name              string
	measured, limited []string
}

var controllerFlags = []controllerFlag{
	{"lowHeap", []string{"freeHeap", "maxHeap"}, []string{"minFreeHeap"}},
	{"lowMemory", []string{"freePhysicalMemory"}, []string{"minFreePhysicalMemory"}},
	{"lowDiskSpace", nil, []string{"minFreeDiskPercentage"}},
	{"lowRamDiskSpace", nil, nil},
	{"tooManyOpenFiles", []string{"openFileDescriptors"}, []string{"maxOpenFileDescriptors", "minFreeFileDescriptors"}},
	{"lowAvailableFiles", nil, []string{"minAvailableFiles"}},
	{"lowMetaSpace", nil, []string{"minFreeMetaSpacePercentage"}},
}

// The slots of the other items.
const (
	filesystemsSlot  = "filesystemAttributes"
	fsTotalSlot      = "totalSpace"
	fsFreeSlot       = "freeSpace"
	fsEntryType      = "platform:FilesystemAttributes" // BFilesystemAttributes, the type of an entry
	watchdogPolicy   = "engineWatchdogPolicy"
	watchdogTimeout  = "engineWatchdogTimeout"
	autoSaveEnabled  = "isStationAutoSaveEnabled"
	autoSaveEvery    = "stationAutoSaveFrequency"
	autoSaveBackups  = "stationSaveBackupCount"
	minFreeFSPercent = 10.0 // the controller default of minFreeDiskPercentage
)

const (
	serviceSource    = "SystemService, one slot load (the declared defaults from the type registry)"
	noTypeNote       = "the SystemService node carries no type"
	faultsNA         = "not applicable: this host has no threshold slots"
	noServiceNote    = "the system section did not answer (no SystemService load): %v"
	notDeclaredNote  = "slot %s is not in the load and the type contract does not declare it on this service"
	notAtDefaultNote = "slot %s is not in the load and the type contract was not read, so a value at its default cannot be told from a missing slot"
	noDefaultSlot    = "slot %s is declared and left out of the load at its default, but the type contract gives no default value: read it in Workbench"
	noValueNote      = "slot %s came without a value"
	notBooleanNote   = "slot %s is not true or false: %v"
	notNumberNote    = "slot %s is not a number: %v"
	flagsNoRegistry  = "only the flags the load carries are listed: a flag at its default (false) is left out of a load, and without the type registry it cannot be told from a slot this service does not have; %s"
	noFlagsNoRead    = "no fault flag in the load and the type contract was not read, so a controller cannot be told from a Supervisor; %s"
	thresholdNone    = "no threshold slot is cited by the sources for this flag"
	flagWarning      = "fault flag %s is true (%s)"
	fsNoVector       = "this service has no filesystemAttributes slot (%s)"
	fsNoEntries      = "filesystemAttributes holds no filesystem entry in the load"
	fsNotRead        = "filesystem %s: slot %s is not in the load or is -1 (not read)"
	fsWarning        = "filesystem %s has %s free (%d of %d KB), under 10%%: 10%% is the controller default (minFreeDiskPercentage)%s"
	fsSupervisorNote = "; this host is a Supervisor, which has no threshold of its own"
	watchdogWarning  = "engineWatchdogPolicy is logOnly: the engine watchdog only logs a hung engine, it does not terminate or restart the station"
	autoSaveWarning  = "isStationAutoSaveEnabled is false: the station is not saved automatically, so changes not saved by hand are lost at a restart"
)
