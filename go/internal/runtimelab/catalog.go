package runtimelab

import "fmt"

// experiment is one of the six lab gaps recorded as LAB-2026-12-14-N in the research corpus.
type experiment struct {
	n     int
	title string
	// manual is why the runner cannot run it ("" for an automated one); steps are the operator checklist.
	manual string
	steps  []string
	// plan is what an automated one does, for the dry run.
	plan []string
}

func (e experiment) gap() string { return fmt.Sprintf("LAB-2026-12-14-%d", e.n) }

// catalog is the six experiments in gap order.
func catalog(o *options) []experiment {
	return []experiment{
		{n: 1, title: "two users write one slot", plan: []string{
			"two sessions, one account each (--credential-env, --credential-env-b), write LabMonitorHold.probe",
			fmt.Sprintf("the second session starts %d ms after the first; the real gap is measured and reported", o.gapMs),
			"reads the final value and the audit rows of the slot (n4_read_audit)"}},
		{n: 2, title: "thread of changed()", plan: []string{
			fmt.Sprintf("sets LabSlowChanged.sleepMs to %d, then writes LabSlowChanged.trigger (changed() sleeps)", o.sleepMs),
			"times the slow write against a quick one on LabThreadProbe, and keeps the timeline of a parallel reader",
			"records the thread names the components report; jcmd Thread.print during the sleep with --jcmd and --jvm-pid"}},
		{n: 3, title: "FIRST-wins coalescing of queued ASYNC posts", plan: []string{
			fmt.Sprintf("holds the engine thread %d ms (LabMonitorHold), then writes LabCoalesce.request 1 then 2", o.holdMs),
			"reads LabCoalesce.received after the hold: which value the action saw"}},
		{n: 4, title: "fan-out cost per browser", manual: "needs N browser clients and 1,000 points", steps: []string{
			"Load a lab station with 1,000 points (kitControl:NumericWritable under one folder) and a page that shows them.",
			"Record a baseline: jcmd <pid> GC.heap_info, and the station CPU (Task Manager or top) with no browser open.",
			"Open N = 1, 5, 10, 20 browser tabs on the page, one subscribed page each, waiting 2 minutes after each step.",
			"After each step record jcmd <pid> GC.heap_info and the station CPU; write the numbers per client.",
			"Close the tabs and confirm the heap and CPU return to the baseline."}},
		{n: 5, title: "monitor deadlock", plan: []string{
			fmt.Sprintf("LabMonitorHold.hold takes the component's own monitor for %d ms on the engine thread", o.holdMs),
			"writes LabMonitorHold.probe meanwhile and times it: blocked until the hold ended, or hung (call timeout)"}},
		{n: 6, title: "-doc help in the web profile", manual: "needs a module with a -doc part", steps: []string{
			"Build a module that has a -doc part (the kit's `--profiles doc`) and install it on the lab station.",
			"Open the station in a browser with the web profile (not Workbench) and select a component of that module.",
			"Look for the type's help page from the web UI (the help link on the property sheet or the right-click menu).",
			"Record: the web profile shows the page / shows nothing / errors, with the URL and the browser console line.",
			"Repeat once from Workbench (Guide on Target) to confirm the -doc part itself is installed."}},
	}
}
