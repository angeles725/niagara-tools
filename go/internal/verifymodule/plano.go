package verifymodule

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/jarversion"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

var (
	imgWRe    = rx(`IMG_W[[:space:]]*=[[:space:]]*[0-9]+`)
	imgHRe    = rx(`IMG_H[[:space:]]*=[[:space:]]*[0-9]+`)
	digitsEnd = rx(`[0-9]+$`)
	overlayRe = regexp.MustCompile(`id="zonas"|id="plano"`)
	viewBoxRe = rx(`viewBox="[^"]*"`)
	pngB64Re  = rx(`data:image/png;base64,[A-Za-z0-9+/=]+`)
)

// plano is --plano: Rc (IMG_W/IMG_H) == Ri (the #planoImg PNG header) == Rv (the zones viewBox) and every
// numeric aspect-ratio == Rc, by cross-multiplication. A viewBox is SVG numbers (1920.5 is valid); one
// whose width or height is no finite number > 0 is a FAIL row.
func plano(args []string, s cli.Stdio) int {
	if len(args) != 1 {
		fmt.Fprintln(s.Err, "usage: verify-module.sh --plano <index.html|jar>")
		return 2
	}
	in, html := args[0], ""
	if !lint.IsFile(in) {
		fmt.Fprintf(s.Err, "verify-module: file not readable: %s\n", in)
		return 3
	}
	if strings.HasSuffix(in, ".jar") {
		var found bool
		if html, found = jarEntry(in, "rc/index.html"); !found {
			fmt.Fprintf(s.Err, "verify-module: no rc/index.html in: %s\n", in)
			return 3
		}
	} else if data, err := os.ReadFile(in); err == nil {
		html = string(data)
	} else { // the bash grepped it into a verdict; it gets none
		fmt.Fprintf(s.Err, "verify-module: cannot read %s: %s\n", in, strerror.Text(err))
		return 3
	}
	p := planoRun{s: s, in: in}
	return p.check(newGrepText(html))
}

// jarEntry is `unzip -p jar name`: false when the jar cannot be read or holds no such entry.
func jarEntry(path, name string) (string, bool) {
	zr, err := jarversion.Open(path)
	if err != nil {
		return "", false
	}
	defer zr.Close()
	_, first := jarversion.Index(zr)
	f, ok := first[name]
	if !ok {
		return "", false
	}
	data, err := jarversion.Read(f)
	return string(data), err == nil
}

type planoRun struct {
	s    cli.Stdio
	in   string
	fail bool
}

func (p *planoRun) row(status, detail string) {
	fmt.Fprintf(p.s.Out, "%-4s  %-9s  %s  %s\n", status, "plano", p.in, detail)
}

func (p *planoRun) check(t grepText) int {
	rcW, rcH := firstDigits(t.only(imgWRe)), firstDigits(t.only(imgHRe))
	if rcW == "" || rcH == "" {
		if t.count(overlayRe) == 0 {
			p.row("SKIP", "not a plano dashboard (3D/self-contained SPA) — IMG_W/IMG_H and overlay markers absent")
			return 0
		}
		p.row("FAIL", "Rc: IMG_W/IMG_H not found")
		return 1
	}
	vb := ""
	if ms := linesHolding(t, `id="zonas"`).only(viewBoxRe); len(ms) > 0 {
		if f := awkFields(strings.TrimSuffix(strings.TrimPrefix(ms[0], `viewBox="`), `"`)); len(f) >= 4 {
			vb = f[2] + " " + f[3]
		}
	}
	if vb == "" {
		p.row("FAIL", `Rv: no id="zonas" viewBox found`)
		return 1
	}
	rv := awkFields(vb)
	if !positive(rv[0]) || !positive(rv[1]) {
		p.row("FAIL", "Rv: viewBox width/height is not a finite number > 0: "+vb)
		return 1
	}
	b64 := ""
	if ms := linesHolding(t, `id="planoImg"`).only(pngB64Re); len(ms) > 0 {
		b64 = strings.TrimPrefix(ms[0], "data:image/png;base64,")
		b64 = b64[:min(64, len(b64))]
	}
	if b64 == "" {
		p.row("FAIL", "Ri: no #planoImg with data:image/png;base64 found")
		return 1
	}
	riW, riH := pngSize(b64)
	if riW == 0 || riH == 0 {
		p.row("FAIL", "Ri: #planoImg PNG header invalid or unreadable")
		return 1
	}
	ri := []string{itoa(int(riW)), itoa(int(riH))}
	p.unless(rcW, rcH, ri[0], ri[1], fmt.Sprintf("Rc(%s/%s) != Ri(%s/%s): IMG_W/IMG_H vs intrinsic PNG", rcW, rcH, ri[0], ri[1]))
	p.unless(rcW, rcH, rv[0], rv[1], fmt.Sprintf("Rv(%s/%s) != Rc(%s/%s): viewBox vs IMG_W/IMG_H", rv[0], rv[1], rcW, rcH))
	for _, ln := range linesHolding(t, "aspect-ratio:").lines {
		p.aspect(ln, rcW, rcH)
	}
	if !p.fail {
		p.row("PASS", fmt.Sprintf("Rc=%s/%s Ri=%s/%s Rv=%s/%s — all agree", rcW, rcH, ri[0], ri[1], rv[0], rv[1]))
		return 0
	}
	return 1
}

// firstDigits is `| grep -oE '[0-9]+$' | head -1` over grep -o matches.
func firstDigits(ms []string) string {
	for _, m := range ms {
		if d := digitsEnd.FindString(m); d != "" {
			return d
		}
	}
	return ""
}

// linesHolding is what `grep <fixed text> file` prints, as the next grep in the pipe reads it.
func linesHolding(t grepText, s string) grepText {
	var out grepText
	for _, ln := range t.lines {
		if strings.Contains(ln, s) && t.shown(ln) {
			out.lines = append(out.lines, ln)
		}
	}
	return out
}
