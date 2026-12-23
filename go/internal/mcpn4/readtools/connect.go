// Package readtools holds the read-only station tools of the mcp-n4 server
// (mcp-n4-kit/mcp_n4/tools_read.py:198-822 and its TOOLS table): n4_connect,
// n4_describe_session, the tree reads, the BQL bulk reads, the station file reads and the spy
// page read; every
// other read tool still answers jsonrpc.NotImplemented.
package readtools

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/tiers"
)

// Connect is n4_connect: it replaces any session with one on a configured station whose real
// stationName equals expected_station (default: the NAME), and reports its version tier.
func (t *Tools) Connect(args *pyjson.Object) (*pyjson.Object, error) {
	ctx := t.Ctx
	ctx.Close() // first, so any failure below never leaves the old session active
	v, _ := args.Get("station")
	name := v.(string) // validated against the schema: a required string
	if len(ctx.Stations) == 0 {
		return nil, toolError("no station is configured: start the server with --station NAME=URL")
	}
	url, ok := ctx.Stations[name]
	if !ok {
		return nil, toolError("unknown station %s: configured stations are %s (set with --station NAME=URL)",
			pyjson.StrRepr(name), strings.Join(ctx.StationNames(), ", "))
	}
	insecure := slices.Contains(ctx.InsecureTLS, name)
	if insecure && !slices.Contains(ctx.AllowInsecureTLSCredentials, name) {
		return nil, toolError("n4_connect refuses to send credentials to station %s: it is on --insecure-tls, so its "+
			"certificate is not verified and the credentials could go to an impostor; start the server with "+
			"--allow-insecure-tls-credentials %s to allow it", name, name)
	}
	prefix := ctx.CredentialEnv
	user, secret := ctx.Getenv(prefix+"_USER"), ctx.Getenv(prefix+"_PASSWORD")
	if user == "" || secret == "" {
		return nil, toolError("credentials missing: set env vars %s_USER and %s_PASSWORD", prefix, prefix)
	}
	ctx.SetSecret(secret)
	if !utf8.ValidString(user) || !utf8.ValidString(secret) {
		// Python's UnicodeEncodeError named the bad character's position (R8-D19)
		return nil, toolError("credentials are not valid UTF-8: check env vars %s_USER and %s_PASSWORD", prefix, prefix)
	}
	credentials := ctx.CredentialsFingerprint(user, secret)
	if block := ctx.AuthBlockFor(credentials); block != "" {
		// the same credentials just failed: one more try would only near the lock-out
		return nil, toolError("%s", block)
	}
	ctx.UseCredentials(credentials)
	client, err := t.NewClient(box.Config{BaseURL: url, Username: user, Password: secret,
		Timeout: ctx.HTTPTimeout, InsecureTLS: insecure, AllowHTTP: ctx.AllowHTTP, LoadWait: ctx.LoadWait,
		AuthPause: ctx.AuthCooldown},
		func(e *box.Error) { ctx.NoteAuthFailure(e) })
	if err != nil {
		return nil, err
	}
	root, nodes, err := open(client)
	if err != nil {
		client.Close()
		return nil, err
	}
	ctx.ClearAuthLatch() // these credentials logged in: an earlier failure is moot
	var stationName any
	if node, ok := lookup(nodes, "stationName").(*pyjson.Object); ok {
		stationName = lookup(node, "v")
	}
	expected := name
	if e, ok := args.Get("expected_station"); ok {
		expected = e.(string)
	}
	if s, ok := stationName.(string); !ok || s != expected {
		client.Close()
		msg := "station identity mismatch: expected " + pyjson.StrRepr(expected) + " but connected to " + pyjson.Repr(stationName)
		if found, ok := stationName.(string); ok && found != "" {
			// about/serverName is the host name, not the station's (retro R1 M6, #860)
			msg += ". The name compared is the station's own (stationName), not about/serverName, which is the host name. " +
				"If " + pyjson.StrRepr(found) + " is the station you meant, call n4_connect again with expected_station " +
				pyjson.StrRepr(found)
		}
		return nil, toolError("%s", msg)
	}
	version, versionError := detectVersion(client)
	if err := checkExpectedVersion(args, version); err != nil {
		client.Close()
		return nil, err
	}
	ctx.Session = session.NewSession(client, expected, client.BaseURL(), root, version, ctx.Scrub(versionError))
	ctx.Session.User = user
	out := obj("station_name", expected, "base_url", client.BaseURL(), "root_handle", root, "mode", ctx.Mode())
	ctx.AddTierReport(out, ctx.Session)
	ctx.AddAuthReport(out)
	if warning := staleBinaryWarning(startup); warning != "" {
		out.Set("warning", warning)
	}
	return out, nil
}

// open logs in and loads the root one level deep: the root handle and the flat nodes.
func open(client Client) (any, *pyjson.Object, error) {
	root, err := client.Open()
	if err != nil {
		return nil, nil, err
	}
	var handle any
	if r, ok := root.(*pyjson.Object); ok {
		handle = lookup(r, "h")
	}
	if !pyjson.Truthy(handle) {
		return nil, nil, &box.Error{Kind: box.KindBox, Msg: "station returned no root handle"}
	}
	nodes, err := client.LoadTree(RootOrd, 1, box.LoadOptions{Handle: handle})
	return handle, nodes, err
}

// detectVersion is _detect_version: the oBIX productVersion, or "" and why. It never fails a
// connect: one GET, never retried, and an undetected version is tier C, so a failure here only
// makes the server stricter. A 401/403 may count as a failed login, so it is reported.
func detectVersion(client Client) (version, why string) {
	about, ok := client.(aboutReader)
	if !ok {
		return "", "this client cannot read " + tiers.AboutPath
	}
	text, err := about.About(0, 0)
	var be *box.Error
	var typed jsonrpc.PyTyped
	switch {
	case errors.As(err, &be) && be.IsAuth():
		return "", fmt.Sprintf("%s refused: %s; the station may count it as a failed login, so check "+
			"that this user may read oBIX before reconnecting", tiers.AboutPath, be.Msg)
	case errors.As(err, &be) && be.Code == 403:
		return "", fmt.Sprintf("%s refused: %s; this user may not read oBIX, so the version is unknown "+
			"(the session stays open)", tiers.AboutPath, be.Msg)
	case errors.As(err, &be) && be.Code == 410:
		return "", fmt.Sprintf("%s unreadable: %s; the station answers 410 while its oBIX network is disabled: "+
			"set Drivers/ObixNetwork enabled true to detect the version", tiers.AboutPath, be.Msg)
	case errors.As(err, &be):
		return "", fmt.Sprintf("%s unreadable: %s", tiers.AboutPath, be.Msg)
	case errors.As(err, &typed):
		return "", fmt.Sprintf("%s unreadable (%s)", tiers.AboutPath, typed.PyType())
	case err != nil:
		return "", tiers.AboutPath + " unreadable (Exception)"
	}
	if version = tiers.ProductVersion(text); version == "" {
		return "", tiers.AboutPath + " has no productVersion"
	}
	return version, ""
}

// DescribeSession is n4_describe_session: the session, the server mode, the configured station
// names (never their URLs) and the server block (serverBlock). It works without a session.
func (t *Tools) DescribeSession(*pyjson.Object) (*pyjson.Object, error) {
	ctx, sess := t.Ctx, t.Ctx.Session
	names := []any{}
	for _, n := range ctx.StationNames() {
		names = append(names, n)
	}
	out := obj("connected", sess != nil, "station_name", nil, "base_url", nil)
	if sess != nil {
		out.Set("station_name", sess.StationName)
		out.Set("base_url", sess.BaseURL)
	}
	out.Set("mode", ctx.Mode())
	out.Set("server_version", t.ServerVersion)
	out.Set("configured_stations", names)
	ctx.AddTierReport(out, sess)
	ctx.AddAuthReport(out)
	server, warning := serverBlock()
	out.Set("server", server)
	if warning != "" {
		out.Set("warning", warning)
	}
	return out, nil
}

func obj(kv ...any) *pyjson.Object {
	o := pyjson.NewObject()
	for i := 0; i < len(kv); i += 2 {
		o.Set(kv[i].(string), kv[i+1])
	}
	return o
}

func lookup(o *pyjson.Object, k string) any {
	v, _ := o.Get(k)
	return v
}
