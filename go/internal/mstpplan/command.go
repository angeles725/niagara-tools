package mstpplan

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// Exit codes of mstp-plan.
const (
	ExitOK       = 0 // the plan has no conflict
	ExitConflict = 1 // a reserved, out-of-range or used MAC / device ID (all listed on stderr)
	ExitUsage    = 2 // bad arguments or an unreadable --existing file
)

const usage = `usage: mstp-plan --first-mac N --count N [--dip 7] [--id-base 2000] [--max-master 127]
       [--reserved-max 3] [--label Device] [--label-start 1] [--existing mac_device_id.csv] [--format md|csv]
       [--max-masters mac:max,mac:max] [--station-mac 0] [--max-gap 10]
Plans MS/TP MACs set by DIP switches (switch n = 2^(n-1)): MAC, switches ON, device ID = id-base + MAC.
--max-masters lists the field masters and their Max Master (the station is a master at --station-mac with --max-master): a device MAC is then
refused only when no master below it has a Max Master at or above it, and a Max Master of the highest-MAC master more than --max-gap above the
highest MAC is a warning. Vendor text and an inference, not the standard.
`

// Main implements mstp-plan.
func Main(args []string, s cli.Stdio) int {
	fs := flag.NewFlagSet("mstp-plan", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	o := Options{}
	fs.IntVar(&o.FirstMAC, "first-mac", -1, "")
	fs.IntVar(&o.Count, "count", 0, "")
	fs.IntVar(&o.Dip, "dip", 7, "")
	fs.IntVar(&o.IDBase, "id-base", 2000, "")
	fs.IntVar(&o.MaxMaster, "max-master", 127, "")
	fs.IntVar(&o.ReservedMax, "reserved-max", 3, "")
	fs.IntVar(&o.LabelStart, "label-start", 1, "")
	fs.StringVar(&o.Label, "label", "Device", "")
	existing := fs.String("existing", "", "")
	format := fs.String("format", "md", "")
	masters := fs.String("max-masters", "", "")
	fs.IntVar(&o.StationMAC, "station-mac", 0, "")
	fs.IntVar(&o.MaxGap, "max-gap", 10, "")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || o.FirstMAC < 0 || o.Count < 1 || o.Dip < 1 ||
		o.Dip > 8 || (*format != "md" && *format != "csv") {
		fmt.Fprint(s.Err, usage)
		return ExitUsage
	}
	var err error
	if *masters != "" {
		if o.Masters, err = ParseMasters(*masters); err != nil || o.StationMAC < 0 || o.StationMAC > 127 || o.MaxGap < 0 {
			fmt.Fprintf(s.Err, "mstp-plan: %v\n%s", errOr(err, "--station-mac must be 0 to 127 and --max-gap 0 or more"), usage)
			return ExitUsage
		}
	}
	if o.Existing, err = ReadExisting(*existing); err != nil {
		fmt.Fprintf(s.Err, "mstp-plan: %v\n", err)
		return ExitUsage
	}
	rows, conflicts := Build(o)
	if len(conflicts) > 0 {
		for _, c := range conflicts {
			fmt.Fprintf(s.Err, "mstp-plan: %s\n", c)
		}
		return ExitConflict
	}
	for _, w := range Warnings(o, rows) {
		fmt.Fprintf(s.Err, "mstp-plan: %s\n", w)
	}
	write(s.Out, rows, *format, o.Masters != nil)
	return ExitOK
}

func errOr(err error, msg string) error {
	if err != nil {
		return err
	}
	return errors.New(msg)
}

func write(w io.Writer, rows []Row, format string, covered bool) {
	extraCSV, extraMD, cell := "", "", func(r Row) string { return "" }
	if covered {
		extraCSV, extraMD, cell = ",max_master", " Max Master |", func(r Row) string { return r.Coverage }
	}
	if format == "csv" {
		fmt.Fprintln(w, "label,mac,switches_on,device_id"+extraCSV)
	} else if covered {
		fmt.Fprint(w, "| Label | MAC | Switches ON | Device ID |"+extraMD+"\n|---|---|---|---|---|\n")
	} else {
		fmt.Fprint(w, "| Label | MAC | Switches ON | Device ID |\n|---|---|---|---|\n")
	}
	for _, r := range rows {
		on := make([]string, len(r.Switches))
		for i, n := range r.Switches {
			on[i] = strconv.Itoa(n)
		}
		if format == "csv" {
			fmt.Fprintf(w, "%s,%d,%s,%d", r.Label, r.MAC, strings.Join(on, " "), r.DeviceID)
			if covered {
				fmt.Fprint(w, ","+cell(r))
			}
			fmt.Fprintln(w)
		} else {
			fmt.Fprintf(w, "| %s | %d | %s | %d |", r.Label, r.MAC, strings.Join(on, ", "), r.DeviceID)
			if covered {
				fmt.Fprint(w, " "+cell(r)+" |")
			}
			fmt.Fprintln(w)
		}
	}
}
