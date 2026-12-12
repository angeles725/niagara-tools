package readtools

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/safety"
)

// n4_export_audit (#1197): AuditHistory and SecurityHistory each to its own CSV under
// <state-dir>/exports/, the server naming the file (as n4_export_history does), with the SHA-256
// of each file in the reply. The station is only read: one fixed query per history. Both histories
// roll (500 records by default) and their records carry no signature, so the copy is the only
// durable evidence; the hash proves the copy has not changed since the export, nothing more.

// auditExportSpec is one history of the export: the query, the columns it is read by and written
// under, and the word in the file name.
type auditExportSpec struct {
	word, name, query string
	fields            []string
	note              string // why the history may be unreadable
}

var auditExportSpecs = []auditExportSpec{
	{"audit", bql.AuditHistoryName, bql.AuditRecordsQuery, auditFields, msgAuditUnreadable},
	{"security", bql.SecurityHistoryName, bql.SecurityRecordsQuery, securityFields, msgSecurityUnread},
}

// Messages of n4_export_audit, as data.
const (
	msgExportAuditHash = "the SHA-256 proves the copy has not changed since this export, not that the station's records were intact " +
		"before the export: the records carry no signature or hash"
	msgExportAuditCut = "the read was cut at max_rows (or the response size cap): the file holds the newest %d records of the range; " +
		"the oldest record it holds is %s; older records of the range were not written"
	msgExportAuditNone = "no history could be read; no file was written: %s"
)

// auditHistoryRead is what one history answered.
type auditHistoryRead struct {
	spec      auditExportSpec
	id        string
	rows      []*pyjson.Object
	truncated bool
	failure   string // the station refused the read (not an AuthError)
}

// ExportAudit is n4_export_audit.
func (t *Tools) ExportAudit(args *pyjson.Object) (*pyjson.Object, error) {
	params, err := bql.HistoryParams(strArg(args, "period", ""), strArg(args, "start", ""), strArg(args, "end", ""))
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	station := t.Ctx.Session.StationName
	reads := make([]auditHistoryRead, len(auditExportSpecs))
	for i, spec := range auditExportSpecs {
		id, err := bql.ResolveHistoryId(spec.name, station)
		if err != nil {
			return nil, toolError("%s", err.Error())
		}
		reads[i] = auditHistoryRead{spec: spec, id: id}
	}
	dir := t.stateDir()
	if err := safety.CheckStateDir(dir); err != nil {
		return nil, toolError("%s", err.Error())
	}
	start := t.Ctx.Clock()
	maxRows, timeout := intArg(args, "max_rows", exportDefaultRows), intArg(args, "timeout_s", historyDefaultTimeout)
	readable := 0
	for i := range reads { // every history is read before any file is written: a failed export leaves none
		if err := t.readAuditHistory(&reads[i], params, maxRows, timeout); err != nil {
			return nil, err
		}
		if reads[i].failure == "" {
			readable++
		}
	}
	if readable == 0 {
		return nil, toolError(msgExportAuditNone, reads[0].failure)
	}
	return t.writeAuditExport(args, params, reads, start)
}

// readAuditHistory reads the newest maxRows records of r's history in the range, newest first. An
// AuthError and a failure that is not the station's answer fail the call; a station answer that
// refuses the read is r.failure.
func (t *Tools) readAuditHistory(r *auditHistoryRead, params string, maxRows, timeout int) error {
	ord, err := bql.ComposeFilteredHistoryOrd(r.id, params, r.spec.query, "", bql.AuditOrder)
	if err != nil {
		return toolError("%s", err.Error())
	}
	columns, rows, cut, _, err := t.fetchHistory(ord, maxRows, timeout)
	if err == nil {
		r.rows, err = bql.ByPosition(columns, rows, r.spec.fields)
	}
	if err != nil {
		if e := unreadable(r.id, err); e == err {
			return err
		}
		r.failure = fmt.Sprintf(r.spec.note, r.id, err.Error())
		return nil
	}
	r.truncated = cut
	return nil
}

// writeAuditExport writes one file per readable history and builds the reply.
func (t *Tools) writeAuditExport(args *pyjson.Object, params string, reads []auditHistoryRead, start float64) (*pyjson.Object, error) {
	at, files, total, written := time.Now(), []any{}, 0, []string{}
	for _, r := range reads {
		entry := obj("history_id", r.id, "path", nil, "columns", strs(r.spec.fields), "rows", 0, "first_timestamp", nil,
			"last_timestamp", nil, "sha256", nil, "bytes", nil, "truncated", false)
		if r.failure != "" {
			entry.Set("note", r.failure)
			files = append(files, entry)
			continue
		}
		if err := t.writeAuditFile(entry, r, at); err != nil {
			for _, p := range written { // the export is all or nothing
				os.Remove(p)
			}
			return nil, err
		}
		p, _ := entry.Get("path")
		written = append(written, pyjson.Str(p))
		files, total = append(files, entry), total+len(r.rows)
	}
	t.recordRead("n4_export_audit", "", args, total)
	out := obj("files", files, "rows_total", total)
	for _, k := range []string{"period", "start", "end"} {
		if v, ok := args.Get(k); ok {
			out.Set(k, v)
		}
	}
	if params != "" && strArg(args, "period", "") == "" {
		out.Set("range", params)
	}
	out.Set("hash_note", msgExportAuditHash)
	out.Set("elapsed_ms", int(math.RoundToEven((t.Ctx.Clock()-start)*1000)))
	return out, nil
}

// writeAuditFile writes r's records, oldest first, to a new private file and fills entry from the
// file as it is on disk (its digest is that of the bytes read back).
func (t *Tools) writeAuditFile(entry *pyjson.Object, r auditHistoryRead, at time.Time) error {
	path := safety.Join(t.stateDir(), exportSubdir, exportFileName(t.Ctx.Session.StationName+"-"+r.spec.word, at))
	if err := exportDir(safety.Dirname(path)); err != nil {
		return exportWriteFailed(path, err)
	}
	var b strings.Builder
	b.WriteString(csvLine(r.spec.fields))
	for i := len(r.rows) - 1; i >= 0; i-- {
		cells := make([]string, len(r.spec.fields))
		for j, f := range r.spec.fields {
			cells[j] = cell(r.rows[i], f)
		}
		b.WriteString(csvLine(cells))
	}
	err := writePrivate(path, func(f *os.File) error { _, err := f.WriteString(b.String()); return err })
	if err != nil {
		return exportWriteFailed(path, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return exportWriteFailed(path, err)
	}
	sum := sha256.Sum256(data)
	entry.Set("path", path)
	entry.Set("rows", len(r.rows))
	entry.Set("sha256", hex.EncodeToString(sum[:]))
	entry.Set("bytes", len(data))
	entry.Set("truncated", r.truncated)
	if n := len(r.rows); n > 0 {
		first, last := cell(r.rows[n-1], "timestamp"), cell(r.rows[0], "timestamp")
		entry.Set("first_timestamp", first)
		entry.Set("last_timestamp", last)
		if r.truncated {
			entry.Set("note", fmt.Sprintf(msgExportAuditCut, n, first))
		}
	}
	return nil
}
