package citeresolve

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// cardRow is the TSV row of a corpus cite on a fixture card.
func cardRow(card string, line int, block, locator, status, detail string) string {
	path := filepath.Join("testdata", "kit", card)
	return strings.Join([]string{path, strconv.Itoa(line), "corpus", block, locator, status, detail}, "\t") + "\n"
}

const (
	file2001 = "niagara-mental-model-bloque2001.md"
	file2002 = "niagara-mental-model-bloque2002.md"
	head2002 = "# Block 2002 — Corrected by several blocks"
)

func TestCorrectedBlockGoldens(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		card   string
		strict bool
		code   int
		out    string // the whole stdout
		err    string // a substring of stderr
	}{
		{"a cited block with a correction is a WARN row", "types/corrected-warn.md", false, 0,
			cardRow("types/corrected-warn.md", 3, "B2001", "", "CORRECTED_BLOCK",
				"B2001 corrected by B2010 (2026-12-14), note at line 7 of "+file2001+
					"; re-read this claim, or cite B2010 on this card; was RESOLVED: # Block 2001 — Corrected once"),
			"kit-cite-resolve: 1 pointers: CORRECTED_BLOCK 1"},
		{"--strict turns the WARN into a failure", "types/corrected-warn.md", true, 1,
			cardRow("types/corrected-warn.md", 3, "B2001", "", "CORRECTED_BLOCK",
				"B2001 corrected by B2010 (2026-12-14), note at line 7 of "+file2001+
					"; re-read this claim, or cite B2010 on this card; was RESOLVED: # Block 2001 — Corrected once"),
			"strict findings: LIVE 1, HISTORY 0"},
		{"the correcting block cited on the same line is clean", "types/corrected-same-line.md", true, 0,
			"", "RESOLVED 2"},
		{"the correcting block cited elsewhere on the card is clean", "types/corrected-same-card.md", true, 0,
			"", "RESOLVED 2"},
		{"a block with no note is clean", "types/corrected-none.md", true, 0, "", "RESOLVED 1"},
		{"several corrections on one block name each correcting block once", "types/corrected-multi.md", false, 0,
			cardRow("types/corrected-multi.md", 3, "B2002", "", "CORRECTED_BLOCK",
				"B2002 corrected by B2010 (2026-12-14), B2011 (2026-12-20), notes at lines 7, 13, 19 of "+file2002+
					"; re-read this claim, or cite B2010, B2011 on this card; was RESOLVED: "+head2002),
			"CORRECTED_BLOCK 1"},
		{"citing one of several correcting blocks still names the other", "types/corrected-partial.md", true, 1,
			cardRow("types/corrected-partial.md", 3, "B2002", "", "CORRECTED_BLOCK",
				"B2002 corrected by B2010 (2026-12-14), notes at lines 7, 19 of "+file2002+
					"; re-read this claim, or cite B2010 on this card; was RESOLVED: "+head2002) +
				cardRow("types/corrected-partial.md", 3, "B2011", "", "RESOLVED", "# Block 2011 — Correcting block"),
			"RESOLVED 1, CORRECTED_BLOCK 1"},
		{"a history card records what was true and is not flagged", "retros/corrected-history.md", true, 0, "",
			"RESOLVED 1"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			args := []string{filepath.Join("testdata", "kit", tt.card)}
			if tt.strict {
				args = append([]string{"--strict"}, args...)
			}
			code, out, errs := run(t, rootArgs(t, args...)...)
			if tt.out != "" && out != tt.out || tt.out == "" && strings.Contains(out, "CORRECTED_BLOCK") {
				t.Errorf("stdout:\n%s\nwant:\n%s", out, tt.out)
			}
			if code != tt.code || !strings.Contains(errs, tt.err) {
				t.Errorf("exit %d, stderr %q; want exit %d, stderr ~%q", code, errs, tt.code, tt.err)
			}
		})
	}
}

// TestCorrectedBaseline: an entry `<card> <cited> <correcting>` in <kit>/cite-corrected-baseline.txt
// accepts that correction, so a known stale claim does not fail --strict; the row stays RESOLVED and names it.
func TestCorrectedBaseline(t *testing.T) {
	t.Parallel()
	r := fixtureRoots(t)
	kit := t.TempDir()
	if err := os.MkdirAll(filepath.Join(kit, "types"), 0o755); err != nil {
		t.Fatal(err)
	}
	card := filepath.Join(kit, "types", "c.md")
	for path, text := range map[string]string{
		card:                                     "# c\n\nA claim `[ev: corpus B2001]`.\nAnother `[ev: corpus B2002]`.\n",
		filepath.Join(kit, "BUILD-STATE.src.md"): "# source\n",
		filepath.Join(kit, "cite-corrected-baseline.txt"): "# known\ntypes/c.md B2001 B2010\ntypes/c.md B2002 B2010\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"--strict", "--kit", kit, "--research", r.Research, "--modules", r.Modules,
		"--memory", r.Memory, card}
	code, out, errs := run(t, args...)
	flagged := strings.Count(out, "\tCORRECTED_BLOCK\t") == 1 && strings.Contains(out, "B2002\t\tCORRECTED_BLOCK\t")
	accepted := strings.Contains(out, "B2001\t\tRESOLVED\t") && strings.Contains(out, "baselined in "+baselineFile)
	if code != 1 || !flagged || !accepted {
		t.Errorf("exit %d, stdout %q, stderr %q; want B2001 baselined (RESOLVED), B2002 flagged (B2011 not accepted)",
			code, out, errs)
	}
}

func TestCorrectionNoteParsing(t *testing.T) {
	t.Parallel()
	text := strings.Join([]string{
		"> **Corrected by B7 (2026-12-14):** a",
		"> **Corrected by B8/B9 (2026-12-15):** two blocks",
		"> **Corrected by B10 and B11:** no date",
		"A note in prose: **Corrected by B12 (2026-12-14):** not a note",
		"> **CORRECTED by [B13] §13.2.** the old style is not this format",
		"- [Block 29] — corrected by §1303.3",
	}, "\n")
	got := parseCorrections(strings.Split(text, "\n"))
	want := []correction{{1, "B7", "2026-12-14"}, {2, "B8", "2026-12-15"}, {2, "B9", "2026-12-15"},
		{3, "B10", ""}, {3, "B11", ""}}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("note %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}
