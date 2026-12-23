package blackbox

// The password of n4_create_user is in no output channel: not the reply of a dry run or an
// execution, not stdout or stderr, not the journal or the audit file or any file of the state
// directory, not the session retro draft, not a station error that echoes it. One test runs the whole
// flow (a successful create, refusals, a batch the station fails after the add, the rollback) and
// greps everything.

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html"
	"net/url"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// leakyPassword has the characters a station echoes in another spelling: quotes, angle brackets, an
// ampersand and a backslash.
const leakyPassword = `Qu"art<z>&Maple\4821`

// tape records every raw line the server answers.
type tape struct {
	t    *testing.T
	r    *userRig
	seen strings.Builder
}

// call is tools/call of tool: the decoded result, and its text.
func (c *tape) call(tool string, args Args) (map[string]any, string) {
	c.t.Helper()
	line := c.r.Srv.Line(RPC("tools/call", Args{"name": tool, "arguments": args}, 1))
	c.seen.WriteString(line + "\n")
	var reply map[string]any
	if err := json.Unmarshal([]byte(line), &reply); err != nil {
		c.t.Fatalf("%s: %v", tool, err)
	}
	result, _ := reply["result"].(map[string]any)
	text := ""
	if content, _ := result["content"].([]any); len(content) > 0 {
		first, _ := content[0].(map[string]any)
		text, _ = first["text"].(string)
	}
	return result, text
}

// forms are the spellings of a password a leak could use.
func forms(password string) map[string]string {
	jsonText, _ := json.Marshal(password)
	var raw strings.Builder // JSON as the journal writes it: no \u003c for <, > and &
	enc := json.NewEncoder(&raw)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(password)
	return map[string]string{"plain": password, "json": strings.Trim(string(jsonText), `"`), "html": html.EscapeString(password),
		"json unescaped": strings.Trim(strings.TrimSpace(raw.String()), `"`),
		"url":            url.QueryEscape(password), "base64": base64.StdEncoding.EncodeToString([]byte(password)),
		"base64url": base64.URLEncoding.EncodeToString([]byte(password)), "hex": hex.EncodeToString([]byte(password))}
}

// leaks are the channels (name -> content) that show the password in any spelling.
func leaks(password string, channels map[string]string) (out []string) {
	for name, content := range channels {
		for kind, form := range forms(password) {
			if strings.Contains(content, form) {
				out = append(out, name+" shows the "+kind+" form")
			}
		}
	}
	return out
}

func TestCreateUserPasswordIsInNoOutputChannel(t *testing.T) {
	t.Parallel()
	r := newUserRig(t, func(u *userOptions) {
		u.env[userEnvName] = leakyPassword
		u.env["LABPW_WEAK"] = leakyPassword[:8] // too short, and a refusal must not echo it
	})
	tp := &tape{t: t, r: r}
	echo := func(op map[string]any) error { // a station that repeats the value in its refusal, in three spellings
		value, _ := Dig(op, "b", "v").(string)
		quoted, _ := json.Marshal(value)
		return errors.New("ValueError: password " + value + " is not accepted; json " + strings.Trim(string(quoted), `"`) +
			"; html " + html.EscapeString(value))
	}

	// a successful create, with its dry run
	args := userArgs("bob", "operator")
	dry, _ := tp.call("n4_create_user", args)
	ok, _ := tp.call("n4_create_user", Execute(args, Dig(dry, "structuredContent", "confirmation_token")))
	if Dig(ok, "structuredContent", "verdict") != "verified" {
		t.Fatalf("create: %v", ok)
	}
	// refusals: a weak password, a role that does not exist, a scheme that does not exist
	weak := userArgs("carl")
	weak["password_env"] = "LABPW_WEAK"
	if res, _ := tp.call("n4_create_user", weak); res["isError"] != true {
		t.Errorf("a weak password was accepted: %v", res)
	}
	tp.call("n4_create_user", userArgs("carl", "ghost"))
	tp.call("n4_create_user", withArgs(userArgs("carl"), Args{"authentication_scheme": "Nope"}))
	// a batch the station fails after the add, echoing the password: in-doubt, the user left disabled
	r.Station.SetFaults(boxstation.Faults{Refuse: func(_ *boxstation.Station, key string, arg map[string]any) error {
		ops, _ := arg["ops"].([]any)
		if op, _ := firstOp(ops); key == "syncTo" && strings.HasSuffix(op["n"].(string), "/authenticator/password") {
			return echo(op)
		}
		return nil
	}})
	doubtArgs := userArgs("dora", "operator")
	dry, _ = tp.call("n4_create_user", doubtArgs)
	res, text := tp.call("n4_create_user", Execute(doubtArgs, Dig(dry, "structuredContent", "confirmation_token")))
	if res["isError"] != true || !strings.Contains(text, "is in-doubt") || !strings.Contains(text, "DISABLED") ||
		!strings.Contains(text, "***") { // the echo was there, and it is hidden
		t.Fatalf("the failed batch answered %q", text)
	}
	// the rollback of each batch: the completed one removes bob, the in-doubt one is refused by design
	r.Station.SetFaults(boxstation.Faults{})
	batches, _ := tp.call("n4_list_batches", Args{})
	for _, b := range objects(Dig(batches, "structuredContent", "batches")) {
		if b["tool"] != "n4_create_user" {
			continue
		}
		rb, text := tp.call("n4_rollback", Args{"batch_id": b["batch_id"]})
		if b["state"] == "in-doubt" && !strings.Contains(text, "is in-doubt") {
			t.Errorf("the rollback of the in-doubt batch answered %q", text)
		}
		if b["state"] == "completed" {
			rb, text = tp.call("n4_rollback", Execute(Args{"batch_id": b["batch_id"]}, Dig(rb, "structuredContent", "confirmation_token")))
			if Dig(rb, "structuredContent", "verdict") != "verified" {
				t.Errorf("rollback of the completed batch: %v %q", rb, text)
			}
		}
	}
	tp.call("n4_session_retro_draft", Args{"since": "2000-01-01T00:00:00Z"})
	r.Srv.Close() // ends the server: its stderr is complete
	channels := map[string]string{"stdout": tp.seen.String(), "stderr": r.Srv.Proc().Stderr(), "state directory": r.state(t)}
	if lines := r.state(t); !strings.Contains(lines, "n4_create_user") || !strings.Contains(lines, `"phase": "intent"`) {
		t.Fatalf("the journal or the audit holds no batch of the tool: %q", lines)
	}
	for _, leak := range leaks(leakyPassword, channels) {
		t.Error(leak)
	}
	for _, leak := range leaks(leakyPassword[:8], map[string]string{"stdout": tp.seen.String()}) {
		t.Error("the weak password: " + leak)
	}
}

// firstOp is the first op of a syncTo argument.
func firstOp(ops []any) (map[string]any, bool) {
	if len(ops) == 0 {
		return map[string]any{"n": ""}, false
	}
	op, ok := ops[0].(map[string]any)
	if _, named := op["n"].(string); !named {
		op = map[string]any{"n": ""}
	}
	return op, ok
}
