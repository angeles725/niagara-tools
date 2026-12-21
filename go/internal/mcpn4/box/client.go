package box

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The box.py constants the read side uses.
const (
	ProtocolVersion    = "2.3"
	Channel            = "ssession"
	SessionComponentID = "cs1"    // the session component makessc creates and callssc addresses
	DefaultRootHandle  = "2"      // what loadRoot answers; pass root["h"] rather than rely on it
	MaxPendingEvents   = 500      // events kept in PendingEvents; the oldest go first
	FirstPollDelay     = 0.1      // seconds: the first sleep of a load polling window
	MaxPollDelay       = 0.8      // seconds: the cap of one sleep
	MaxPollWait        = 3.0      // seconds: the default total sleep of one polling window
	DefaultTimeout     = 20.0     // seconds: the socket timeout of every request
	MaxReplyBytes      = 32 << 20 // byte cap of one BOX reply (the same 32 MB as GetOrd)
)

// Config is the BoxClient constructor's arguments. Zero Timeout and LoadWait take the Python
// defaults (20 s, MaxPollWait); a zero MaxReplyBytes takes MaxReplyBytes.
type Config struct {
	BaseURL, Username, Password string
	Timeout                     float64
	InsecureTLS, AllowHTTP      bool
	LoadWait                    float64
	MaxReplyBytes               int
	// Interrupt cancels every request in flight or to come when done (the server's Ctrl-C or
	// SIGTERM); nil never cancels. The session's del outlives it: see Close.
	Interrupt context.Context
	// CallContext is the context of the tool call in progress (nil, or returning nil: Interrupt),
	// so that a cancelled call stops its requests. It derives from Interrupt.
	CallContext func() context.Context
	// AuthPause is the seconds no request is sent after a 401; zero takes DefaultAuthPause.
	AuthPause float64
}

// Client is box.BoxClient. It is not safe for concurrent use, like the Python client.
type Client struct {
	baseURL, username, auth string
	timeout                 float64
	insecureTLS             bool
	// LoadWait is the total sleep of one load polling window (--load-wait).
	LoadWait float64
	// MaxReplyBytes caps one BOX reply: a longer one is refused, never parsed in part.
	MaxReplyBytes int
	// OnAuthError is called with each AuthError before it is returned (the server latches on it
	// even where a caller swallows the error). It never changes what the caller sees.
	OnAuthError func(*Error)
	// Sleep pauses between load polls (seconds); tests replace it to record the schedule.
	Sleep func(seconds float64)
	// FrameCap is the most messages CallMany puts in one frame (0: MaxFrameMessages).
	FrameCap int
	// OnFrame is called with each frame sent (its seq, message count and first message's key);
	// New sets it from MCP_N4_BOX_TRACE (see frameTrace). Frames counts them either way.
	OnFrame func(seq, messages int, key string)

	mu               sync.Mutex // guards jar, clients (http_client.go) and paused: GetOrd runs from several goroutines
	paused           authPause
	authPause        time.Duration
	now              func() time.Time // tests replace it to end the pause
	jar              http.CookieJar
	clients          map[time.Duration]*http.Client
	interrupt        context.Context
	callContext      func() context.Context
	seq              int
	frames           int // BOX frames POSTed: Call is one, CallMany one per FrameCap messages
	sid              any
	pending          []any
	dropped          int
	loadsOutstanding int
	handles          handleCache
	types            *pyjson.Object // LoadTypes: every type entry the station sent, by spec
}

// New is BoxClient(...): it refuses an http:// URL unless AllowHTTP, and any other scheme,
// with Python's ValueError text.
func New(cfg Config) (*Client, error) {
	if strings.HasPrefix(cfg.BaseURL, "http://") && !cfg.AllowHTTP {
		return nil, &pyjson.ValueError{Msg: "refusing http:// (password would travel in clear); use https"}
	}
	if !strings.HasPrefix(cfg.BaseURL, "http://") && !strings.HasPrefix(cfg.BaseURL, "https://") {
		return nil, &pyjson.ValueError{Msg: "base_url must start with https://"}
	}
	c := &Client{baseURL: strings.TrimRight(cfg.BaseURL, "/"), username: cfg.Username,
		timeout: cfg.Timeout, insecureTLS: cfg.InsecureTLS, LoadWait: cfg.LoadWait,
		MaxReplyBytes: cfg.MaxReplyBytes,
		interrupt:     cfg.Interrupt,
		callContext:   cfg.CallContext,
		auth:          "Basic " + base64.StdEncoding.EncodeToString([]byte(cfg.Username+":"+cfg.Password)),
		Sleep:         func(s float64) { time.Sleep(time.Duration(s * float64(time.Second))) },
		now:           time.Now,
		OnFrame:       frameTrace()}
	if cfg.AuthPause <= 0 {
		cfg.AuthPause = DefaultAuthPause
	}
	c.authPause = time.Duration(cfg.AuthPause * float64(time.Second))
	if c.timeout <= 0 {
		c.timeout = DefaultTimeout
	}
	if c.interrupt == nil {
		c.interrupt = context.Background()
	}
	if c.LoadWait <= 0 {
		c.LoadWait = MaxPollWait
	}
	if c.MaxReplyBytes <= 0 {
		c.MaxReplyBytes = MaxReplyBytes
	}
	return c, nil
}

// String is repr(client): never the password.
func (c *Client) String() string {
	return fmt.Sprintf("BoxClient(base_url=%s, username=%s)", pyjson.StrRepr(c.baseURL),
		pyjson.StrRepr(c.username))
}

// BaseURL is the station URL without trailing slashes.
func (c *Client) BaseURL() string { return c.baseURL }

// SID is the session id ("make" result), nil when no session is open.
func (c *Client) SID() any { return c.sid }

func (c *Client) authError(code int, channel, key string) *Error {
	e := &Error{Kind: KindAuth, Msg: AuthMessage(code), Channel: channel, Key: key}
	if c.OnAuthError != nil {
		c.OnAuthError(e)
	}
	return e
}

// Call is BoxClient.call: one BOX frame, the reply's first message body.
func (c *Client) Call(channel, key string, body any) (any, error) {
	return c.call(c.ctx(), channel, key, body)
}

// ctx is what every request but the session's del runs on.
func (c *Client) ctx() context.Context {
	if c.callContext != nil {
		if ctx := c.callContext(); ctx != nil {
			return ctx
		}
	}
	return c.interrupt
}

// call is Call on ctx: the request is cancelled when ctx is done.
func (c *Client) call(ctx context.Context, channel, key string, body any) (any, error) {
	reply, err := c.exchange(ctx, []any{obj("r", 0, "t", "rt", "c", channel, "k", key, "b", body)}, channel, key)
	if err != nil {
		return nil, err
	}
	return c.unwrap(reply, channel, key)
}

// mapError is the except chain shared by every request: a refused redirect as it is, 401/403
// as AuthError, other statuses as BoxError (badRequest: get_ord's 400 wording), transport
// failures as "transport failure: ...".
func (c *Client) mapError(err error, channel, key string, badRequest bool) error {
	var st *httpStatus
	var tf *transportFailure
	switch {
	case errors.As(err, &st) && (st.code == 401 || st.code == 403):
		return c.authError(st.code, channel, key)
	case errors.As(err, &st) && st.code == 400 && badRequest:
		return boxError("HTTP 400 from station: the ORD or BQL query was rejected "+
			"(check the type spec, column names and where clause)", channel, key)
	case errors.As(err, &st):
		return boxError(fmt.Sprintf("HTTP %d from station", st.code), channel, key)
	case errors.As(err, &tf):
		return boxError("transport failure: "+tf.text, channel, key)
	}
	return err
}
