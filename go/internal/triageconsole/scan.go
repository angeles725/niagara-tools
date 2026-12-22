package triageconsole

import (
	"strings"
)

// block is the WARNING/SEVERE header being read and what its continuation lines added.
type block struct {
	level, ts, tag, hdrMsg string
	exClass, exMsg         string
	ownFKey, ownFDisp      string
}

// scanner is the awk program of the bash triage-console.sh: one record per console line, a pending block
// flushed into a channel (C1 own frame, C3a [sys] fatal, C2 own tag, C2b own path, or a site class) when the
// next header, the next file or the end arrives.
type scanner struct {
	pkg, ownPath   string
	ownTag, modPfx map[string]bool
	site           bool

	groups map[string]*group
	order  []string // insertion order of groups, for gawk's for-in order
	sites  map[string]*siteGroup
	raw    map[string]bool

	hasBlk bool
	blk    block
}

func newScanner(pkg, tags, prefixes string, site bool) *scanner {
	return &scanner{
		pkg: pkg, ownPath: strings.ReplaceAll(pkg, ".", "/"), ownTag: set(tags), modPfx: set(prefixes), site: site,
		groups: map[string]*group{}, sites: map[string]*siteGroup{}, raw: map[string]bool{},
	}
}

// file feeds one console: its first record flushes a block left open by the previous file.
func (s *scanner) file(content string) {
	if content == "" {
		return // awk reads no record from an empty file (and runs no FNR == 1 rule)
	}
	s.flush()
	for _, line := range strings.Split(strings.TrimSuffix(content, "\n"), "\n") {
		s.line(line)
	}
}

func (s *scanner) line(line string) {
	f1, f2 := levelField(line)
	if isLevel(f1) && strings.HasPrefix(f2, "[") {
		s.flush()
		s.header(line, f1)
	} else if s.hasBlk {
		s.continuation(line)
	}
}

// header reads "LEVEL [time][tag] message": a one-line channel is recorded here, any other WARNING or SEVERE
// opens a block.
func (s *scanner) header(line, f1 string) {
	lvn := normLevel(f1)
	rest := from(line, len(f1)+3) // skips "LEVEL [" assuming one blank, as the awk did
	closeTs := strings.IndexByte(rest, ']')
	if closeTs < 0 {
		return
	}
	ts, rest2 := rest[:closeTs], rest[closeTs+1:]
	if !strings.HasPrefix(rest2, "[") {
		return
	}
	closeTag := strings.IndexByte(rest2, ']')
	if closeTag < 0 {
		return
	}
	tag, msg := rest2[1:closeTag], from(rest2, closeTag+3) // one byte after "]" is skipped
	switch {
	case tag == "sys.xml" && severe(lvn): // C3b, single line
		s.record("WARNING"+subsep+norm(msg)+subsep+"[sys.xml]", ts, "WARNING", msg, "[sys.xml]")
	case tag == "sys.registry" && lvn == "SEVERE": // C3c, single line
		s.registry(ts, msg)
	case severe(lvn):
		s.hasBlk, s.blk = true, block{level: lvn, ts: ts, tag: tag, hdrMsg: msg}
	}
}

// continuation adds a line of the open block: its first own frame and its first exception.
func (s *scanner) continuation(line string) {
	cont := strings.TrimLeft(line, " \t")
	if strings.HasPrefix(cont, "at ") {
		if s.blk.ownFKey == "" && strings.HasPrefix(cont[3:], s.pkg) {
			s.blk.ownFKey, s.blk.ownFDisp = frameKey(cont[3:]), frameDisp(cont[3:])
		}
		return
	}
	if s.blk.exClass != "" {
		return
	}
	if cp := strings.IndexByte(cont, ':'); cp >= 0 {
		if cand := cont[:cp]; exceptionClass(cand) {
			s.blk.exClass = cand
			s.blk.exMsg = strings.TrimLeft(from(cont, cp+3), " \t\n\v\f\r") // the byte after ':' is skipped
		}
	} else if exceptionClass(cont) {
		s.blk.exClass = cont
	}
}

func exceptionClass(c string) bool {
	return c != "" && !strings.Contains(c, " ") &&
		(strings.HasSuffix(c, "Exception") || strings.HasSuffix(c, "Error") || strings.HasSuffix(c, "Throwable") ||
			strings.HasPrefix(c, "java.") || strings.HasPrefix(c, "javax."))
}

// frameKey: "pkg.Cls.mth(File.java:N)" -> "Cls.mth" (the grouping key, no line number).
func frameKey(at string) string {
	clsMth := at
	if p := strings.IndexByte(at, '('); p >= 0 {
		clsMth = at[:p]
	}
	return lastTwo(clsMth)
}

// frameDisp: "pkg.Cls.mth(File.java:N)" -> "Cls.mth(File.java:N)" (the display keeps the site).
func frameDisp(at string) string {
	p := strings.IndexByte(at, '(')
	if p < 0 {
		return at
	}
	return lastTwo(at[:p]) + at[p:]
}

func lastTwo(clsMth string) string {
	if parts := split(clsMth, "."); len(parts) >= 2 {
		return parts[len(parts)-2] + "." + parts[len(parts)-1]
	}
	return clsMth
}

func (s *scanner) record(key, ts, level, msg, frame string) {
	g, ok := s.groups[key]
	if !ok {
		g = &group{level: level, msg: msg, frame: frame}
		s.groups[key] = g
		s.order = append(s.order, key)
	}
	g.at(ts)
}

// registry is C3c: [sys.registry] Missing class( for)? "?Prefix:Type with Prefix an own module prefix.
func (s *scanner) registry(ts, msg string) {
	p := strings.Index(msg, "Missing class")
	if p < 0 {
		return
	}
	rest := strings.TrimLeft(msg[p+len("Missing class"):], " \t")
	if strings.HasPrefix(rest, "for") {
		rest = strings.TrimLeft(rest[3:], " \t")
	}
	rest = strings.TrimPrefix(rest, `"`)
	colon := strings.IndexByte(rest, ':')
	if colon < 0 || !s.modPfx[rest[:colon]] {
		return
	}
	s.record("SEVERE"+subsep+norm(msg)+subsep+"[sys.registry]", ts, "SEVERE", msg, "[sys.registry]")
}

// exception is how a row shows the block's exception: its simple class, and its message when there is one.
func (b block) exception() string {
	simple := b.exClass[strings.LastIndexByte(b.exClass, '.')+1:]
	if b.exMsg == "" {
		return simple
	}
	return simple + ": " + b.exMsg
}

func (s *scanner) flush() {
	if !s.hasBlk {
		return
	}
	s.hasBlk = false
	b, lvn := s.blk, s.blk.level
	switch {
	case b.ownFKey != "": // C1 own frame
		msg := b.hdrMsg
		if b.exClass != "" {
			msg = b.exception()
		}
		s.record(lvn+subsep+b.exClass+subsep+norm(b.exMsg)+subsep+b.ownFKey, b.ts, lvn, msg, b.ownFDisp)
	case b.tag == "sys" && lvn == "SEVERE" && b.exClass != "": // C3a [sys] fatal
		s.record(lvn+subsep+b.exClass+subsep+norm(b.exMsg)+subsep+"[sys]", b.ts, lvn, b.exception(), "[sys]")
	case severe(lvn) && (s.ownTag[b.tag] || s.ownPath != "" && strings.Contains(b.hdrMsg, s.ownPath)): // C2, C2b
		s.record(lvn+subsep+norm(b.hdrMsg)+subsep+b.tag, b.ts, lvn, b.hdrMsg, "["+b.tag+"]")
	case s.site:
		s.siteRecord(b)
	}
}
