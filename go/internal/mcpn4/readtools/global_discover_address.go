package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The address read of n4_global_discover: for each device type present, one BQL select per address
// field of its driver (addressFields), so a column the station cannot resolve fails alone. A value
// the station did not give is null, never guessed.

// addrResult is the address of one device and, when it could not be read whole, why.
type addrResult struct{ addr, note any }

// deviceAddresses reads the address of every device in devices (the field devices), by slot path.
// err is only an error that fails the whole call.
func (t *Tools) deviceAddresses(devices []*pyjson.Object, base string, maxRows, timeout int) (map[string]addrResult, error) {
	out := map[string]addrResult{}
	var types []string
	byType := map[string][]string{}
	for _, row := range devices {
		typ, path := cellText(row, "Type"), cellText(row, "Slot Path")
		if _, seen := byType[typ]; !seen {
			types = append(types, typ)
		}
		byType[typ] = append(byType[typ], path)
	}
	for _, typ := range types {
		fields, known := addressFields[moduleOf(typ)]
		if !known {
			for _, path := range byType[typ] {
				out[path] = addrResult{nil, fmt.Sprintf("no address path is known for type %s: not read", typ)}
			}
			continue
		}
		values, failed := map[string]map[string]any{}, []string{}
		for _, f := range fields {
			col, why, err := t.addressColumn(base, typ, f, maxRows, timeout)
			if err != nil {
				return nil, err
			}
			if why != "" {
				failed = append(failed, fmt.Sprintf("%s (%s)", f.key, why))
			}
			values[f.key] = col
		}
		for _, path := range byType[typ] {
			out[path] = addressOf(path, fields, values, failed, typ)
		}
	}
	return out, nil
}

// addressOf is the address object of one device, null with a note when no field gave a value.
func addressOf(path string, fields []addrField, values map[string]map[string]any, failed []string, typ string) addrResult {
	addr, given := pyjson.NewObject(), false
	for _, f := range fields {
		v := values[f.key][path]
		addr.Set(f.key, v)
		given = given || v != nil
	}
	switch {
	case len(failed) == len(fields):
		return addrResult{nil, fmt.Sprintf("the address query for %s failed: %s", typ, strings.Join(failed, "; "))}
	case !given:
		return addrResult{nil, fmt.Sprintf("the station gave no value for the address columns of %s (slot absent or no value)", typ)}
	case len(failed) > 0:
		return addrResult{addr, fmt.Sprintf("a field is null because its query failed: %s", strings.Join(failed, "; "))}
	}
	return addrResult{addr, nil}
}

// addressColumn runs one address select; the values by slot path, or why it failed.
func (t *Tools) addressColumn(base, typ string, f addrField, maxRows, timeout int) (map[string]any, string, error) {
	columns, raw, _, _, err := t.query(base, "select slotPath, "+f.column+" from "+typ, maxRows, timeout)
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(columns, raw, []string{"Slot Path", "Value"})
	}
	if err != nil {
		section, err := t.sectionError(err)
		if err != nil {
			return nil, "", err
		}
		return nil, cellText(section, "error"), nil
	}
	out := map[string]any{}
	for _, row := range rows {
		out[cellText(row, "Slot Path")] = textOrNull(cellText(row, "Value"))
	}
	return out, "", nil
}
