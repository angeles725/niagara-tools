package blackbox

// The rig of the n4_spyder_program tests: a verified writes-allowed server and a Spyder whose
// loaded ControlProgram holds a BacnetNIFolder of two analog inputs, plus what the fake controller
// does for compile and spyderDownload (a job that ends at once, and its readLog).

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	programTool = "n4_spyder_program"
	progOrd     = Folder + "/Sp"
)

// progRig is the rig plus the jobs the fake Spyder ran.
type progRig struct {
	*Rig
	sp       string // the Spyder's handle
	inv      *invocations
	compile  string // the state the compile job ends in
	download string
	jobs     int
	nested   bool // the BacnetNIFolder is under SpyderApplicationLogic, else directly under ControlProgram
}

// actions are the actions the station accepted other than the job log reads.
func (p *progRig) actions() (out [][2]string) {
	for _, i := range p.inv.get() {
		if i[0] != "readLog" {
			out = append(out, i)
		}
	}
	return out
}

// newProgRig builds a Spyder Sp with objects COMP1_A and RA_T named after their slots.
func newProgRig(t *testing.T, nested bool) *progRig {
	t.Helper()
	p := &progRig{Rig: verifiedRig(t), compile: "success", download: "success", nested: nested}
	p.sp = p.Add("3", "Sp", spyderType).Handle
	p.Station.Do(func(st *boxstation.Station) {
		n := st.ByHandle(p.sp)
		for _, kv := range [][3]string{{"validateStatus", "baja:Integer", "0"}, {"compileStatusFlag", "baja:Integer", "0"},
			{"deviceStatus", "baja:Integer", "1"}} {
			n.Children = append(n.Children, &boxstation.Node{Name: kv[0], Type: kv[1], Value: kv[2]})
		}
		holder := st.Component(n, "ControlProgram", "honeywellSpyderTool:ControlProgram", "")
		if nested {
			holder = st.Component(holder, "SpyderApplicationLogic", "honeywellSpyderTool:SpyderApplicationLogic", "")
		}
		folder := st.Component(holder, "BacnetNIFolder", "honeywellBacnetSpyder:BacnetNIFolder", "")
		for _, name := range []string{"COMP1_A", "RA_T"} {
			o := st.Component(folder, name, "honeywellBacnetSpyder:NetworkAnalogInput", "")
			o.Children = append(o.Children, &boxstation.Node{Name: "objectName", Type: "baja:String", Value: name})
		}
	})
	p.inv = recordInvocations(p.Rig, nil)
	p.Station.Do(func(st *boxstation.Station) { st.Respond = p.respond })
	return p
}

func (p *progRig) respond(st *boxstation.Station, action string, n *boxstation.Node) (any, bool) {
	switch action {
	case "compile", "spyderDownload":
		state := p.compile
		if action == "spyderDownload" {
			state = p.download
		}
		p.jobs++
		jobs := st.Component(comServices(st), "JobService", "baja:Folder", "")
		if existing := comServices(st).Child("JobService"); existing != nil && existing != jobs {
			jobs = existing
		}
		name := "SpyderJob" + string(rune('0'+p.jobs))
		job := st.Component(jobs, name, "honeywellSpyderTool:SpyderDownloadJob", "")
		job.Children = append(job.Children, &boxstation.Node{Name: "jobState", Type: "baja:JobState", Value: state})
		return map[string]any{"t": "baja:Ord", "v": "slot:/Services/JobService/" + name}, true
	case "readLog":
		return map[string]any{"t": "baja:String", "v": "Message|t|Compiling the logic|\nSuccess|t|Job Success|\n"}, true
	}
	return nil, false
}

// objectName is the objectName the station holds for the object slot.
func (p *progRig) objectName(slot string) (v any) {
	p.Station.Do(func(st *boxstation.Station) {
		holder := st.ByHandle(p.sp).Child("ControlProgram")
		if p.nested {
			holder = holder.Child("SpyderApplicationLogic")
		}
		v = holder.Child("BacnetNIFolder").Child(slot).Child("objectName").Value
	})
	return v
}

var progArgs = Args{"ord": progOrd, "object_names": []any{
	map[string]any{"slot": "COMP1_A", "name": "COMP_A"}, map[string]any{"slot": "RA_T", "name": "RA_TEMP"}}, "download": "full"}
