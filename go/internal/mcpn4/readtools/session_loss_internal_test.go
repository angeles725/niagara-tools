package readtools

import (
	"errors"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
)

// A lost session in one ord's result of a batch load fails the call (#1536); any other failure of an ord
// stays that ord's own result.
func TestFailingResultIsTheFirstLostSessionOrAuthErrorOfABatch(t *testing.T) {
	lost := &box.Error{Kind: box.KindBox, Msg: "com.tridium.box.ServerSessionException: Could not find Server Session", Station: true}
	other, auth := errors.New("no such slot"), &box.Error{Kind: box.KindAuth, Msg: "HTTP 401"}
	for name, tc := range map[string]struct {
		res  []box.LoadResult
		want error
	}{
		"none":             {[]box.LoadResult{{}, {}}, nil},
		"an ord's failure": {[]box.LoadResult{{Err: other}, {}}, nil},
		"a lost session":   {[]box.LoadResult{{Err: other}, {Err: lost}}, lost},
		"an auth error":    {[]box.LoadResult{{Err: auth}}, auth},
	} {
		if got := failingResult(tc.res); got != tc.want {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}
