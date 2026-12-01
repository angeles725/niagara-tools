package writeops

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
)

// webServiceOrd holds requireHttpsForPasswords, the station's rule that a password is only decoded
// from a request that arrived over https.
const webServiceOrd = "station:|slot:/Services/WebService"

// requireHTTPSForPasswords is what the dry run shows of that rule: "true" or "false" when the station
// exposes the slot, "unknown" when it does not (a load omits a slot at its default, so an absent slot
// is never guessed) or the WebService cannot be read. It is shown to the operator and decides nothing.
func requireHTTPSForPasswords(c plan.Client) string {
	nodes, err := c.LoadTree(webServiceOrd, 1, box.LoadOptions{})
	if err != nil || box.Node(nodes, "requireHttpsForPasswords") == nil {
		return "unknown"
	}
	switch value := strings.ToLower(fmt.Sprint(box.ChildValue(box.Children(nodes, ""), "requireHttpsForPasswords", ""))); value {
	case "true", "false":
		return value
	}
	return "unknown"
}
