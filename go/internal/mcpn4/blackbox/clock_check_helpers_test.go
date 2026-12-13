package blackbox

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// n4_clock_check fixtures. The sysInfo page is the recorded one (boot 15 nov 2026 20:50 CST, now 16 nov
// 2026 00:44 CST, 14034.985 s of ticks between them) with its two printed times replaced; the platform
// slot names (timeZone, systemTime; the NTP service's enabled, syncAtBoot and timeServers) are from the
// 4.14.0.162 sources and the fake station, not captures of a station.
const (
	clkBoot    = "15 nov 2026 20:50 CST"
	clkNow     = "16 nov 2026 00:44 CST"
	clkLogNeed = "sys.engine"
	clkAudNeed = "Time Synch"
)

// clkRig is a connected servlet rig serving a sysInfo page with the times given and a platform
// services folder with the SystemService (no NTP service).
func clkRig(t *testing.T, boot, now string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	page := string(shxSpyFixture(t, "sysinfo.html"))
	page = strings.Replace(strings.Replace(page, "16 nov 2026 00:44 CST", now, 1), "15 nov 2026 20:50 CST", boot, 1)
	shxServeSpy(sv, rtSysInfo, boxstation.SpyPage{Body: []byte(page)})
	r.Station.Do(func(st *boxstation.Station) {
		svc := st.Root()
		for _, n := range []string{"Services", "PlatformServices", "SystemService"} {
			svc = st.Component(svc, n, "baja:Component", "")
		}
		svc.Type = "platform:SystemPlatformServiceQnx"
		svc.Children = append(svc.Children, &boxstation.Node{Name: "timeZone", Type: "baja:String", Value: "America/Mexico_City"},
			&boxstation.Node{Name: "systemTime", Type: "baja:AbsTime", Value: "2026-11-16T00:44:10.000-06:00"})
	})
	return r, sv
}

// clkNtp adds an NTP platform service with the slots given and one time server.
func clkNtp(r *Rig, enabled, syncAtBoot string) {
	r.Station.Do(func(st *boxstation.Station) {
		ntp := st.Component(st.Root().Child("Services").Child("PlatformServices"), "NtpPlatformServiceQnx", "platform:NtpPlatformServiceQnx", "")
		ntp.Children = append(ntp.Children, &boxstation.Node{Name: "enabled", Type: "baja:Boolean", Value: enabled},
			&boxstation.Node{Name: "syncAtBoot", Type: "baja:Boolean", Value: syncAtBoot})
		servers := st.Component(ntp, "timeServers", "platform:NtpServerVector", "")
		servers.Children = append(servers.Children, &boxstation.Node{Name: "server1", Type: "baja:String", Value: "pool.ntp.org"})
	})
}

// clkEvents routes the two event reads of the tool by the text each query holds.
func clkEvents(sv *boxstation.Servlets, log, audit string) {
	routeOrds(sv, boxstation.OrdRoute{Needle: clkLogNeed, Body: []byte(log)}, boxstation.OrdRoute{Needle: clkAudNeed, Body: []byte(audit)})
}
