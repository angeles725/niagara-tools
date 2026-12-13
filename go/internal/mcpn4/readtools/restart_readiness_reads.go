package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The tables of n4_restart_readiness: the networks (their driver), the devices (their saved health), the tuning
// policies, the writable proxy points and the NRIO modules.

const (
	rdyNetworks = "networks"
	rdyDevices  = "devices"
	rdyPolicies = "policies"
	rdyPointsT  = "points"
	rdyModules  = "nrio_modules"
)

// rdyPolicy is one tuning policy's write flags (nil: the station gave none).
type rdyPolicy struct {
	path               string
	start, up, enabled any
	maxWrite           any
	network            string
	onNrio             bool
}

// rdyPoint is one writable proxy point and the verdict reached for it.
type rdyPoint struct {
	path, driver, network, device, policyName string
	policy                                    *rdyPolicy
	fallbackNull                              bool
	in1, in8, expiry                          any
	deviceDown                                any // true, false, or nil when not read
	verdict, text, note                       string
}

// rdyRun is one report.
type rdyRun struct {
	t       *Tools
	limit   int
	scope   string
	notes   []any
	reasons map[string]string // table -> why it was not read
	cut     bool

	networks map[string]string
	devices  map[string]any
	policies map[string]*rdyPolicy // network path + "\x00" + name
	points   []*rdyPoint
	modules  []*pyjson.Object
}

// table is the rows of one query by position; ok is false (with the reason kept) when the station refused it.
func (r *rdyRun) table(name, query string, columns []string) ([]*pyjson.Object, bool, error) {
	cols, raw, cut, _, err := r.t.query(r.scope, query, bql.MaxRowsLimit, 60)
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(cols, raw, columns)
	}
	if err != nil {
		section, fatal := r.t.sectionError(err)
		if fatal != nil {
			return nil, false, fatal
		}
		r.reasons[name] = pyjson.Str(lookup(section, "error"))
		return nil, false, nil
	}
	if cut && name == rdyPointsT {
		r.cut = true
	}
	return rows, true, nil
}

// driverOf is the driver a proxy extension type belongs to: bacnet, modbus, nrio or niagara; "" for any other.
func driverOf(proxyType string) string {
	lower := strings.ToLower(proxyType)
	for _, d := range []string{"bacnet", "modbus", "nrio", "niagara"} {
		if strings.Contains(lower, d) {
			return d
		}
	}
	return ""
}

// readTables reads the five tables; a table the station refuses is left out with its reason.
func (r *rdyRun) readTables() error {
	r.reasons, r.networks, r.devices, r.policies = map[string]string{}, map[string]string{}, map[string]any{}, map[string]*rdyPolicy{}
	rows, ok, err := r.table(rdyNetworks, "select slotPath, type from driver:DeviceNetwork", []string{"path", "type"})
	if err != nil {
		return err
	}
	nrio := false
	for _, row := range rows {
		r.networks[cellText(row, "path")] = cellText(row, "type")
		nrio = nrio || driverOf(cellText(row, "type")) == "nrio"
	}
	if rows, ok, err = r.table(rdyDevices, "select slotPath, health.down from driver:Device", []string{"path", "down"}); err != nil {
		return err
	}
	for _, row := range rows {
		r.devices[cellText(row, "path")] = boolCell(cellText(row, "down"))
	}
	if rows, ok, err = r.table(rdyPolicies, tuningSelect, tuningColumns); err != nil {
		return err
	}
	for _, row := range rows {
		path := cellText(row, "Slot Path")
		net := ownerOf(r.networks, path)
		r.policies[net+"\x00"+lastSegment(path)] = &rdyPolicy{path: path, network: net, start: boolCell(cellText(row, "OnStart")),
			up: boolCell(cellText(row, "OnUp")), enabled: boolCell(cellText(row, "OnEnabled")), maxWrite: textOrNull(cellText(row, "MaxWrite")),
			onNrio: driverOf(r.networks[net]) == "nrio"}
	}
	if rows, ok, err = r.table(rdyPointsT, rdyPointsQuery, rdyPointColumns); err != nil {
		return err
	}
	for _, row := range rows {
		if p := r.point(row); p != nil {
			r.points = append(r.points, p)
			nrio = nrio || p.driver == "nrio"
		}
	}
	if !nrio {
		return nil
	}
	rows, ok, err = r.table(rdyModules, "select slotPath, enableCommLossDefaults from nrio:NrioModule", []string{"path", "commLoss"})
	if ok {
		r.modules = rows
	}
	return err
}

const rdyPointsQuery = "select slotPath, type, proxyExt.type, proxyExt.tuningPolicyName, fallback, in1, in8, overrideExpiration from control:ControlPoint"

var rdyPointColumns = []string{"path", "type", "proxy", "policy", "fallback", "in1", "in8", "expiry"}

// point is the writable proxy point of a row, nil for any other point.
func (r *rdyRun) point(row *pyjson.Object) *rdyPoint {
	proxy := strings.TrimSpace(cellText(row, "proxy"))
	if !strings.Contains(cellText(row, "type"), "Writable") || proxy == "" || proxy == nullProxyExt {
		return nil
	}
	path := cellText(row, "path")
	p := &rdyPoint{path: path, driver: driverOf(proxy), network: ownerOf(r.networks, path), device: ownerOf(r.devices, path),
		policyName: strings.TrimSpace(cellText(row, "policy")), fallbackNull: nullStatus(cellText(row, "fallback")),
		in1: statusText(cellText(row, "in1")), in8: statusText(cellText(row, "in8")), expiry: textOrNull(cellText(row, "expiry"))}
	p.policy = r.policies[p.network+"\x00"+p.policyName]
	p.deviceDown = nil
	if down, ok := r.devices[p.device]; ok && p.device != "" {
		p.deviceDown = down
	}
	return p
}

// nullStatus says a StatusNumeric or StatusBoolean cell is null: empty, "null" or with the null status.
func nullStatus(cell string) bool {
	text := strings.TrimSpace(cell)
	return text == "" || strings.EqualFold(text, "null") || strings.Contains(text, "{null}")
}

// statusText is the cell as the station prints it, nil when it is null.
func statusText(cell string) any {
	if nullStatus(cell) {
		return nil
	}
	return strings.TrimSpace(cell)
}
