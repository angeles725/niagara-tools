package spy

import "strings"

// The kinds of a spy page (#1277): a page the station pays for when it is read, or any other.
const (
	KindCostly = "costly"
	KindPage   = "page"
)

// Costly is a family of pages that cost the station: Pattern is the clean path with "*" for any
// one segment (compared without case), Why the cost in one line and Source the code line that
// shows it (block 1484 section 1484.7, Niagara 4.14.0.162). A spy page is written on a web-server
// request thread and the servlet has no limit of its own, so max_rows and max_bytes cut the reply
// on the client and bound none of this work. The table is the one place the families are named.
type Costly struct{ Pattern, Why, Source string }

// CostlyPages is the census of costly pages. A folder page that prints one row per slot is not in
// it: its size is inferred, not read.
var CostlyPages = []Costly{
	{"sysManagers/engineManager/hogs", "builds an array of every component, reads two counters of each and sorts all, then prints 100",
		"baja EngineManager.java:580-625"},
	{"platform diagnostics/*", "starts an operating-system process on the request thread and reads it to the end (flash disk usage runs du -k /)",
		"platform QnxCmdPage.java:28-50"},
	{"localHistory/*", "opens the history table, and may wait in 1 s steps for a table another thread is opening",
		"history BLocalHistoryDatabase.java:497-525"},
	{"console/*", "reads the whole file into memory, and backup files can be large", "ConsoleSpyDir.java:48-63"},
	{"niagaraNetwork/stations/*/pointsClient", "iterates every proxy point of the station link", "SpyPointsClient.java:37-78"},
	{"niagaraNetwork/stations/*/pointsServer", "iterates every subscription of the station link", "SpyPointsServer.java:35-65"},
}

// CostlyOf is the costly family a clean path belongs to, or nil for any other page.
func CostlyOf(clean string) *Costly {
	segs := strings.Split(clean, "/")
	for i := range CostlyPages {
		pat := strings.Split(CostlyPages[i].Pattern, "/")
		if len(pat) != len(segs) {
			continue
		}
		match := true
		for j, p := range pat {
			if p != "*" && !strings.EqualFold(p, segs[j]) {
				match = false
				break
			}
		}
		if match {
			return &CostlyPages[i]
		}
	}
	return nil
}

// Kind is KindCostly for a page of CostlyPages and KindPage for every other.
func Kind(clean string) string {
	if CostlyOf(clean) != nil {
		return KindCostly
	}
	return KindPage
}
