package batserrexit

import (
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/shsrc"
)

// reserved are the words that end a command list without starting a command.
var reserved = []string{"then", "elif", "else", "fi", "do", "done", "esac", "}", ";;"}

// command parses one simple or compound command, with the redirections after a compound one.
func (p *parser) command(stopWords, stopOps []string) *cmd {
	t := p.cur()
	if t == nil || t.Kind == shsrc.NL {
		return nil
	}
	if t.Kind == shsrc.Op {
		if t.Text == "(" {
			return p.subshell(t.Line)
		}
		return nil
	}
	if slices.Contains(stopWords, t.Text) || slices.Contains(reserved, t.Text) {
		return nil
	}
	switch t.Text {
	case "if":
		return p.ifCommand(t.Line)
	case "while", "until":
		return p.whileCommand(t.Text, t.Line)
	case "for", "select":
		return p.forCommand(t.Line)
	case "case":
		return p.caseCommand(t.Line)
	case "{":
		return p.group(t.Line)
	case "function":
		p.i += 2
		if p.isOp("(") {
			p.i += 2
		}
		return p.definition(nil, t.Line)
	}
	// name() compound
	if p.i+2 < len(p.toks) && p.toks[p.i+1].Kind == shsrc.Op && p.toks[p.i+1].Text == "(" &&
		p.toks[p.i+2].Kind == shsrc.Op && p.toks[p.i+2].Text == ")" {
		p.i += 3
		return p.definition([]string{t.Text}, t.Line)
	}
	return p.simple(t.Line)
}

// simple reads the words of a simple command.
func (p *parser) simple(line int) *cmd {
	c := &cmd{line: line}
	for t := p.cur(); t != nil && t.Kind == shsrc.Word; t = p.cur() {
		c.words = append(c.words, t.Text)
		p.i++
	}
	return c
}

// subshell reads a ( ) subshell from its "(".
func (p *parser) subshell(line int) *cmd {
	p.i++
	c := &cmd{compound: "subshell", line: line}
	c.bodies = append(c.bodies, p.statements(nil, []string{")"}))
	if p.isOp(")") {
		p.i++
	}
	p.redirs()
	return c
}

// ifCommand reads an if from its keyword through fi.
func (p *parser) ifCommand(line int) *cmd {
	p.i++
	c := &cmd{compound: "if", line: line}
	c.conds = append(c.conds, p.statements([]string{"then"}, nil))
	p.i++ // then
	for {
		c.bodies = append(c.bodies, p.statements([]string{"elif", "else", "fi"}, nil))
		if p.isWord("elif") {
			p.i++
			c.conds = append(c.conds, p.statements([]string{"then"}, nil))
			p.i++
			continue
		}
		if p.isWord("else") {
			p.i++
			continue
		}
		break
	}
	p.i++ // fi
	p.redirs()
	return c
}

// whileCommand reads a while or until loop from its keyword through done.
func (p *parser) whileCommand(keyword string, line int) *cmd {
	p.i++
	c := &cmd{compound: keyword, line: line}
	c.conds = append(c.conds, p.statements([]string{"do"}, nil))
	p.i++
	c.bodies = append(c.bodies, p.statements([]string{"done"}, nil))
	p.i++
	p.redirs()
	return c
}

// forCommand reads a for or select loop from its keyword through done; its header is skipped.
func (p *parser) forCommand(line int) *cmd {
	p.i++
	c := &cmd{compound: "for", line: line}
	for p.cur() != nil && !p.isWord("do") {
		p.i++
	}
	p.i++
	c.bodies = append(c.bodies, p.statements([]string{"done"}, nil))
	p.i++
	p.redirs()
	return c
}

// caseCommand reads a case from its keyword through esac; each branch's pattern is skipped.
func (p *parser) caseCommand(line int) *cmd {
	p.i++
	c := &cmd{compound: "case", line: line}
	for p.cur() != nil && !p.isWord("in") {
		p.i++
	}
	p.i++
	for {
		p.skipNL()
		if p.cur() == nil || p.isWord("esac") {
			break
		}
		for p.cur() != nil && !p.isOp(")") {
			p.i++
		}
		p.i++
		c.bodies = append(c.bodies, p.statements([]string{"esac"}, []string{";;"}))
		if p.isOp(";;") {
			p.i++
		}
	}
	p.i++
	p.redirs()
	return c
}

// group reads a { } group from its "{".
func (p *parser) group(line int) *cmd {
	p.i++
	c := &cmd{compound: "group", line: line}
	c.bodies = append(c.bodies, p.statements([]string{"}"}, nil))
	p.i++
	p.redirs()
	return c
}

// definition reads the compound command a function definition names.
func (p *parser) definition(words []string, line int) *cmd {
	p.skipNL()
	body := p.command(nil, nil)
	return &cmd{compound: "func", words: words, line: line, bodies: bodyOf(body)}
}

// bodyOf is a function definition's body: the bodies of the compound command it defines.
func bodyOf(c *cmd) [][]*list {
	if c == nil {
		return nil
	}
	return c.bodies
}

// redirs skips the redirections after a compound command (`done < file`, `} 2>&1`).
func (p *parser) redirs() {
	for t := p.cur(); t != nil && t.Kind == shsrc.Word && (strings.ContainsAny(t.Text[:1], "<>0123456789&")); t = p.cur() {
		if !strings.ContainsAny(t.Text, "<>") {
			return
		}
		p.i++
		if (strings.HasSuffix(t.Text, ">") || strings.HasSuffix(t.Text, "<")) && p.cur() != nil && p.cur().Kind == shsrc.Word {
			p.i++
		}
	}
}
