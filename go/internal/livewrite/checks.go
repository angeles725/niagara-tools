package livewrite

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// httpReq is one request of a check or a race.
type httpReq struct {
	method, path, body string
	headers            []string // "Name: value"
	auth               bool
}

// request reads a check or a race request: the body is a string as it is and anything else as JSON, a body that is
// "" is none.
func request(c any, auth bool) httpReq {
	r := httpReq{method: show(get(c, "method")), path: show(get(c, "path")), auth: auth}
	if has(c, "body") {
		r.body = tostring(get(c, "body"))
	}
	h, _ := orDefault(get(c, "headers"), map[string]any{}).(map[string]any)
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		r.headers = append(r.headers, k+": "+show(h[k]))
	}
	return r
}

var codeRe = regexp.MustCompile(`^[0-9]{3}$`)

// cfgEscape escapes a value inside a curl config file string.
func cfgEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}

// httpCall sends r to <station URL><api_base><path> by curl and returns the status code, "000" on a transport failure.
// The credentials go to curl on its config stdin, never on a command line.
func (l *lwc) httpCall(r httpReq, out string) string {
	args := []string{"-sS", "--max-time", "20", "-o", out, "-w", "%{http_code}", "-X", r.method}
	if l.opt.insecure {
		args = append(args, "-k")
	}
	for _, h := range r.headers {
		args = append(args, "-H", h)
	}
	if r.body != "" {
		args = append(args, "-H", "Content-Type: application/json", "--data-raw", r.body)
	}
	url := l.t.url + l.plan.apiBase + r.path
	cmd := exec.Command(l.opt.curl)
	if r.auth {
		args = append(args, "-K", "-", url)
		cmd.Stdin = strings.NewReader(fmt.Sprintf("user = \"%s:%s\"\n", cfgEscape(l.t.user), cfgEscape(l.t.pass)))
	} else {
		args = append(args, url)
	}
	cmd.Args = append(cmd.Args[:1], args...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if ef, err := os.OpenFile(filepath.Join(l.work, "curl.err"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		defer ef.Close()
		cmd.Stderr = ef
	}
	rc := l.wait(cmd)
	if code := stdout.String(); rc == 0 && codeRe.MatchString(code) {
		return code
	}
	return "000"
}

func (l *lwc) verdict(name string, ok bool, detail string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if ok {
		l.pass++
		l.say("  PASS %s", name)
	} else {
		l.fail++
		l.say("  FAIL %s: %s", name, detail)
	}
}

// runCheck sends one check and says whether the status, the jq filter and the text it wants all hold.
func (l *lwc) runCheck(c any) {
	name, out := show(get(c, "name")), filepath.Join(l.work, "check.body")
	r := request(c, get(c, "auth") != false)
	want := []any{get(c, "expect_status")}
	if a, ok := get(c, "expect_status").([]any); ok {
		want = a
	}
	os.WriteFile(out, nil, 0o600)
	status := l.httpCall(r, out)
	if n, _ := strconv.Atoi(status); !hasStatus(want, n) {
		l.verdict(name, false, fmt.Sprintf("status %s, wanted %s", status, line(want)))
		return
	}
	if ej, _ := get(c, "expect_jq").(string); ej != "" && !jqTrue(ej, out) {
		l.verdict(name, false, "the reply does not satisfy jq: "+ej)
		return
	}
	if ec, _ := get(c, "expect_contains").(string); ec != "" {
		if data, _ := os.ReadFile(out); !bytes.Contains(data, []byte(ec)) {
			l.verdict(name, false, "the reply does not contain: "+ec)
			return
		}
	}
	l.verdict(name, true, "")
}

// jqTrue is true when `jq -r filter file` prints exactly true.
func jqTrue(filter, file string) bool {
	out, err := exec.Command("jq", "-r", filter, file).Output()
	return err == nil && strings.TrimRight(string(out), "\n") == "true"
}

// runRace sends all the requests of a race at once and compares the statuses, as a set, with the ones expected.
func (l *lwc) runRace(r any) {
	reqs := list(get(r, "requests"))
	got := make([]string, len(reqs))
	var wg sync.WaitGroup
	for i, rq := range reqs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = l.httpCall(request(rq, true), filepath.Join(l.work, fmt.Sprintf("race.%d.body", i)))
		}()
	}
	wg.Wait()
	var have []any
	for _, g := range got {
		n, _ := strconv.Atoi(g)
		have = append(have, intNum(n))
	}
	gotLine, wantLine := line(sorted(have)), line(sorted(list(get(r, "expect_statuses"))))
	name := show(get(r, "name"))
	if gotLine == wantLine {
		l.verdict(name, true, "")
	} else {
		l.verdict(name, false, fmt.Sprintf("statuses %s, wanted %s", gotLine, wantLine))
	}
}
