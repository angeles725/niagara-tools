package readtoolstest

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// Spy is the spy pages of a Station: SpyPages answer GET <spy root><path>, SpyRequests is every path
// read, decoded, in order.
type Spy struct {
	SpyPages    map[string]*SpyPage
	SpyRequests []string
}

// SpyPage is what GET <spy root><path> answers: Bodies one after the other (the last again once the
// list is spent), or the HTTP status Code (403, 404) to answer instead.
type SpyPage struct {
	Bodies []string
	Code   int
	served int
}

// GetSpy answers from the station's SpyPages like box.Client.GetSpy: a wrong password is an
// AuthError, a missing page a 404, a 403 or 404 an HttpStatusError. SpyRequests is every page path
// read, decoded, in order.
func (c *client) GetSpy(urlPath string, timeout float64, maxBytes int) (*box.File, error) {
	path, _ := url.PathUnescape(strings.TrimPrefix(urlPath, spy.Root))
	c.st.SpyRequests = append(c.st.SpyRequests, path)
	if c.cfg.Password != c.st.Password {
		return nil, c.authError("spy", "get")
	}
	page, ok := c.st.SpyPages[path]
	if !ok {
		page = &SpyPage{Code: 404}
	}
	if page.Code != 0 || len(page.Bodies) == 0 {
		code := page.Code
		if code == 0 {
			code = 404
		}
		return nil, &box.Error{Kind: box.KindHTTPStatus, Msg: fmt.Sprintf("HTTP %d from station", code),
			Channel: "spy", Key: "get", Code: code}
	}
	body := []byte(page.Bodies[min(page.served, len(page.Bodies)-1)])
	page.served++
	ct := "text/html"
	return &box.File{Body: body, ContentType: &ct, ContentLength: pyjson.IntLiteral(fmt.Sprint(len(body)))}, nil
}
