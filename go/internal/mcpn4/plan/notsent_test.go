package plan_test

// An intent that reached the journal but not the disk was never sent, and reads as such (#1787).

import (
	"errors"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/journal"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// unsynced writes every record and reports the intent's sync as failed; with lost, nothing more is
// written after it.
type unsynced struct {
	plan.StateFile
	lost   bool
	broken *bool
}

func (f unsynced) Append(entry *pyjson.Object) error {
	if *f.broken {
		return errors.New("disk gone")
	}
	err := f.StateFile.Append(entry)
	if p, _ := entry.Get("phase"); p == "intent" && err == nil {
		*f.broken = f.lost
		return errors.New("sync failed")
	}
	return err
}

func TestAnIntentThatIsNotSyncedIsRecordedAsNotSent(t *testing.T) {
	r := newRig(t)
	tok := r.dry(t, "n4_set_slot", setArgs())
	r.state.Journal = unsynced{StateFile: r.state.Journal, broken: new(bool)}
	text, isErr, _ := r.execute(t, "n4_set_slot", setArgs(), tok)
	if !isErr || !strings.Contains(text, "nothing was sent") || strings.Contains(text, "in-doubt") {
		t.Fatalf("%v %q", isErr, text)
	}
	if len(r.st.sent) != 0 || r.state.WritesExecuted != 0 {
		t.Fatal("an intent that may not be on disk was sent")
	}
	id := get(r.lines(t, "journal.jsonl")[0], "batch_id").(string)
	view, err := journal.New(r.dir).Read(id)
	if err != nil || get(view, "state") != "not-sent" || get(view, "verdict") != "not_sent" {
		t.Fatal(pyjson.Repr(view), err)
	}
}

func TestANotSentBatchThatCannotBeRecordedIsAnnounced(t *testing.T) {
	r := newRig(t)
	tok := r.dry(t, "n4_set_slot", setArgs())
	r.state.Journal = unsynced{StateFile: r.state.Journal, lost: true, broken: new(bool)}
	text, _, _ := r.execute(t, "n4_set_slot", setArgs(), tok)
	if !strings.Contains(text, "nothing was sent") || !strings.Contains(text, "n4_list_batches may show it in-doubt") {
		t.Fatal(text)
	}
	if len(r.st.sent) != 0 || len(r.lines(t, "journal.jsonl")) != 1 {
		t.Fatalf("%d ops sent, %d journal lines", len(r.st.sent), len(r.lines(t, "journal.jsonl")))
	}
}
