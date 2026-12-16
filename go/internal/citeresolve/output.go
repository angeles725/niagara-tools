package citeresolve

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Row is one output row.
type Row struct {
	Card    string `json:"card"`
	Line    int    `json:"line"`
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	Locator string `json:"locator"`
	Status  Status `json:"status"`
	Detail  string `json:"detail"`
	Scope   Scope  `json:"scope"`
}

func write(w io.Writer, rows []Row, format string) {
	if format == "json" {
		fmt.Fprint(w, "[")
		for i, r := range rows {
			b, _ := json.Marshal(r)
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprintf(w, "\n%s", b)
		}
		fmt.Fprint(w, "\n]\n")
		return
	}
	cell := strings.NewReplacer("\t", " ", "\n", " ", "\r", " ")
	for _, r := range rows {
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\t%s\t%s\n", cell.Replace(r.Card), r.Line, r.Kind, cell.Replace(r.Target),
			cell.Replace(r.Locator), r.Status, cell.Replace(r.Detail))
	}
}
