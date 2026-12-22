package bql

import (
	"fmt"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// ParseCSV is parse_csv: the columns, rows (by column) and whether rows were capped at maxRows,
// from an ITableToCsv body. Repeated headers are made unique; the slot-name cells decoded are
// those at namePositions or, when it is nil, under a NameColumns header. A body without a
// header row and a record whose cell count differs from the header's are a ValueError.
func ParseCSV(text string, maxRows int, namePositions []int) ([]string, []*pyjson.Object, bool, error) {
	r := &reader{text: strings.TrimLeft(text, "\ufeff")}
	header, _, err := r.next()
	if err != nil {
		return nil, nil, false, err
	}
	if len(header) == 0 {
		return nil, nil, false, valueError("the BQL answer has no header row (empty body): it is not a CSV " +
			"table, so no rows can be read from it")
	}
	names := make([]string, len(header))
	for i, h := range header {
		names[i] = Strip(StripControl(h))
	}
	columns := UniqueColumns(names)
	decode := map[int]bool{}
	for i, col := range columns {
		if namePositions == nil && slices.Contains(NameColumns, col) {
			decode[i] = true
		}
	}
	for _, i := range namePositions {
		decode[i] = true
	}
	rows := []*pyjson.Object{}
	for {
		record, ok, err := r.next()
		if err != nil {
			return nil, nil, false, err
		}
		if !ok {
			return columns, rows, false, nil
		}
		if len(record) == 0 {
			continue
		}
		if len(rows) >= maxRows {
			return columns, rows, true, nil
		}
		if len(record) != len(columns) {
			return nil, nil, false, valueError(fmt.Sprintf("the BQL answer is ragged: record %d has %d cell(s), "+
				"the header has %d", len(rows)+1, len(record), len(columns)))
		}
		row := pyjson.NewObject()
		for i, col := range columns {
			cell := StripControl(record[i])
			if decode[i] {
				cell = UnescapeSlot(cell)
			}
			row.Set(col, cell)
		}
		rows = append(rows, row)
	}
}
