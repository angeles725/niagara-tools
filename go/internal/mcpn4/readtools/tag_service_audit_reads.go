package readtools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// The spy page and the licence read of n4_tag_service_audit. The layout of the "Tag rule index info"
// block was not read on a station: it is taken as the rows of the table whose title holds those
// words, name and value in two cells, and anything else is not_checked.

const (
	tsSpyBlock     = "tag rule index info"
	tsNotChecked   = "not_checked"
	tsLicenceName  = "tridium:tags"
	tsLicenceLimit = "dictionary.limit"
)

// tsIndexInfo is the index_info item: the counts of the "Tag rule index info" block of the
// service's spy page, or not_checked with the reason.
func (t *Tools) tsIndexInfo(timeout int) (*pyjson.Object, error) {
	route, _, err := spy.ComponentRoute("/Services/TagDictionaryService")
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	got, page, err := t.spyFetch(route, spy.Limits{MaxRows: 400}, box.MaxSpyBytes, timeout)
	if err != nil {
		return nil, err
	}
	if page == nil {
		return obj("status", tsNotChecked, "path", route, "reason", fmt.Sprintf("the spy page answered %v (http %v)",
			lookup(got, "status"), lookup(got, "http_status"))), nil
	}
	for _, tb := range page.Tables {
		if !strings.Contains(strings.ToLower(tb.Title), tsSpyBlock) {
			continue
		}
		counts := pyjson.NewObject()
		for _, row := range tb.Rows {
			if len(row) == 2 {
				if n, err := strconv.ParseInt(strings.TrimSpace(row[1]), 10, 64); err == nil {
					counts.Set(row[0], n)
				} else {
					counts.Set(row[0], row[1])
				}
			}
		}
		return obj("status", spyOK, "path", route, "counts", counts), nil
	}
	return obj("status", tsNotChecked, "path", route, "reason", "the page holds no table titled 'Tag rule index info'"), nil
}

// tsDictionaryCount is the dictionaries item: how many the service holds against the licence limit
// (the dictionary.limit attribute of the tridium:tags feature), null with a note when the licence
// page does not say.
func (t *Tools) tsDictionaryCount(count, timeout int) (*pyjson.Object, error) {
	out := obj("count", count)
	_, info, _, err := t.licenseRead(timeout)
	if err != nil {
		return nil, err
	}
	note := ""
	if info == nil {
		note = "the licence manager page was not read, so the limit is not known"
	} else {
		note = "the licence page lists no " + tsLicenceName + " feature with a " + tsLicenceLimit + " attribute"
		for i := range info.Features {
			f := &info.Features[i]
			text, ok := f.Attr(tsLicenceLimit)
			if f.Name != tsLicenceName || !ok {
				continue
			}
			note = ""
			if n, err := strconv.Atoi(strings.TrimSpace(text)); err == nil {
				out.Set("licence_limit", n)
				out.Set("over_limit", count > n)
			} else {
				out.Set("licence_limit", text) // none: no limit
				out.Set("over_limit", false)
			}
		}
	}
	if note != "" {
		out.Set("licence_limit", nil)
		out.Set("licence_limit_note", note)
	}
	return out, nil
}
