package boxstation

import "fmt"

// linkKey is the key of a link's check: source handle and slot, target handle and slot.
func linkKey(s, ss, t, ts any) string { return fmt.Sprint(s, "|", ss, "|", t, "|", ts) }

// RefuseLinkCheck makes a check-only checkLinks (c false) of the link from slot srcSlot of the
// component with handle src to slot tgtSlot of the one with handle tgt answer invalid with reason
// (BComponent.checkLink's LinkCheck: v false and the text r). A link the test did not refuse is
// valid. Creating a link (c true) is not affected, so a test can still arrange a link the station
// would refuse when checked.
func (st *Station) RefuseLinkCheck(src, srcSlot, tgt, tgtSlot, reason string) {
	st.Do(func(*Station) {
		if st.linkRefusals == nil {
			st.linkRefusals = map[string]string{}
		}
		st.linkRefusals[linkKey(src, srcSlot, tgt, tgtSlot)] = reason
	})
}
