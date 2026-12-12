package skillfm

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func problems(text string, needName bool) []string {
	var out []string
	for _, p := range Check(text, needName) {
		out = append(out, fmt.Sprintf("%d: %s", p.Line, p.Msg))
	}
	return out
}

// TestCheckAcceptsTheFrontmatterShapesTheCardsUse: folded and literal blocks, quoted and plain scalars, a nested mapping.
func TestCheckAcceptsTheFrontmatterShapesTheCardsUse(t *testing.T) {
	for name, text := range map[string]string{
		"folded block":                         "---\nname: x\ndescription: >-\n  Trigger: build x\n  and more: text\nlicense: Apache-2.0\nmetadata:\n  author: a\n  version: \"0.9\"\n---\nbody: not yaml\n",
		"literal block":                        "---\nname: x\ndescription: |\n  one\n  two\n---\n",
		"double quoted, one line":              "---\nname: x\ndescription: \"Trigger: a — b, \\\"c\\\"\"\n---\n",
		"double quoted, indented continuation": "---\nname: x\ndescription: \"a\n  b\"\n---\n",
		"single quoted":                        "---\nname: x\ndescription: 'it''s: fine'\n---\n",
		"plain with a colon and no space":      "---\nname: x\ndescription: Read http://h:80/x now\n---\n",
		"comment and blank lines":              "---\n# c\nname: x\n\ndescription: d # why\n---\n",
		"crlf":                                 "---\r\nname: x\r\ndescription: d\r\n---\r\n",
	} {
		if got := problems(text, true); len(got) != 0 {
			t.Errorf("%s: %q, want none", name, got)
		}
	}
}

// TestCheckRefusesWhatAStrictParserRefuses pins each refusal with its line number.
func TestCheckRefusesWhatAStrictParserRefuses(t *testing.T) {
	for _, c := range []struct {
		name, text, want string
	}{
		{"no frontmatter", "# title\n", "1: no frontmatter: the file must start with a --- line"},
		{"never closed", "---\nname: x\ndescription: d\n", "1: frontmatter is not closed by a --- line"},
		{"quote closed at column 0", "---\nname: x\ndescription: \"a\nb\"\n---\n", "4: double-quoted scalar is continued at column 0 (an unclosed quote, or a continuation line that is not indented)"},
		{"quote never closed", "---\nname: x\ndescription: \"a\n  b\n---\n", "3: Missing closing quote: the double-quoted scalar is never closed"},
		{"single quote never closed", "---\nname: x\ndescription: 'a\n---\n", "3: Missing closing quote: the single-quoted scalar is never closed"},
		{"text after the closing quote", "---\nname: x\ndescription: \"a\" b\n---\n", "3: unexpected text after the closing quote"},
		{"colon space in a plain scalar", "---\nname: x\ndescription: Trigger: build\n---\n", "3: a plain scalar cannot contain \": \" (mapping values are not allowed here): quote it or use a > block"},
		{"not a pair", "---\nname: x\njust words\n---\n", "3: not a `key: value` pair"},
		{"tab indent", "---\nname: x\nmetadata:\n\tauthor: a\n---\n", "4: tab in indentation"},
		{"duplicate key", "---\nname: x\nname: y\ndescription: d\n---\n", "3: duplicate key \"name\" (first at line 2)"},
		{"missing description", "---\nname: x\n---\n", "1: missing description"},
		{"empty name", "---\nname:\ndescription: d\n---\n", "2: missing name"},
		{"unterminated flow", "---\nname: x\ndescription: [a, b\n---\n", "3: unterminated flow collection"},
	} {
		got := problems(c.text, true)
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: %q, want [%q]", c.name, got, c.want)
		}
	}
}

// TestCheckNameIsRequiredOnlyOfASkill: a prompt.md has a description and no name.
func TestCheckNameIsRequiredOnlyOfASkill(t *testing.T) {
	text := "---\ndescription: d\nargument-hint: \"<x>\"\n---\nbody\n"
	if got := problems(text, false); len(got) != 0 {
		t.Errorf("prompt: %q", got)
	}
	if got := problems(text, true); len(got) != 1 || got[0] != "1: missing name" {
		t.Errorf("skill: %q", got)
	}
}

// TestThePre1171FrontmatterIsRefused: the SKILL.md of build-n4-module-kit before #1171 (a double-quoted description
// continued at column 0) parsed with a warning in the harness and with no error anywhere in CI.
func TestThePre1171FrontmatterIsRefused(t *testing.T) {
	b, err := os.ReadFile("testdata/pre-1171-SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	got := problems(string(b), true)
	if len(got) != 1 || !strings.HasPrefix(got[0], "4: double-quoted scalar is continued at column 0") {
		t.Errorf("got %q, want the column-0 continuation at line 4", got)
	}
}

func TestFilesFindsTheSkillCardsOnly(t *testing.T) {
	root := t.TempDir()
	for _, rel := range []string{"a-kit/skill/SKILL.md", "a-kit/skill/prompt.md", "b-kit/skill/notes.md", "SKILL.md", "x/prompt.md",
		"node_modules/p/skill/SKILL.md", "go/internal/skillfm/testdata/skill/SKILL.md", ".git/skill/SKILL.md"} {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Files(root)
	want := "a-kit/skill/SKILL.md a-kit/skill/prompt.md"
	if err != nil || strings.Join(got, " ") != want {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
}

// TestEveryLiveSkillCardParses is the gate: every skill/SKILL.md and skill/prompt.md of the repository.
func TestEveryLiveSkillCardParses(t *testing.T) {
	root := "../../.."
	files, err := Files(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 4 {
		t.Fatalf("found %q: the gate is vacuous", files)
	}
	for _, rel := range files {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range Check(string(b), filepath.Base(rel) == "SKILL.md") {
			t.Errorf("%s:%d: %s", rel, p.Line, p.Msg)
		}
	}
}
