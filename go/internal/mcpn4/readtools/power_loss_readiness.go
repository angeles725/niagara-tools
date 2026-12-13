package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_power_loss_readiness (#1307): the DataRecoveryService state of a controller, with the warnings its
// settings alone prove. On a JACE-8000 or JACE-9000 that service is the only thing between a
// configuration, history or alarm change and the next station save. Read-only: one slot load of
// Services/PlatformServices at depth 2 (the service is found by its type there, and the SystemService
// beside it tells a controller from a Supervisor); no plan, no token, nothing journaled.

const (
	platformServicesOrd = "station:|slot:/Services/PlatformServices"
	drsTypeSuffix       = "DataRecoveryService"
	plSource            = "BDataRecoveryService.java"
)

// plSlots are the eight slots of the service the tool returns, in reply order
// (BDataRecoveryService.java:210-232, 4.14.0.162).
var plSlots = []string{"enabled", "dataRecoveryStatus", "lastStationSave", "lastStationSaveSuccessful", "persistentStorageSize",
	"tooManySaves", "stationSaveLimit", "alertOnReplay"}

const (
	plLossWindowNote = "what a hard power cut loses depends on what is flagged Non-Critical (such a slot is not recorded) and on files " +
		"outside the three recorded spaces (configuration, history and alarm), which the service never sees; the warnings below are only " +
		"what the settings prove (mcp-n4-kit/README.md, 'Power loss readiness')"
	plDetailView = "the detail is the spy page sysManagers/dataRecoveryManager (n4_spy_page, or n4_dr_load_report for the ranked sources): " +
		"it takes the block monitor while it renders, so read it once and never poll it"
	plNotApplicable = "a Supervisor (a PC host) has no recovery store: the host test is valid only on a QNX host with /dev/chunkfs or an " +
		"NPSDK host with a mount path, and a service there would fault (BDataRecoveryService.java:633-659)"
)

// PowerLossReadiness is n4_power_loss_readiness.
func (t *Tools) PowerLossReadiness(args *pyjson.Object) (*pyjson.Object, error) {
	nodes, err := t.Ctx.Session.Client.(Client).LoadTree(platformServicesOrd, 2, box.LoadOptions{})
	if err != nil {
		section, fatal := t.sectionError(err)
		if fatal != nil {
			return nil, fatal
		}
		return obj("status", notChecked, "reason", "the PlatformServices folder could not be loaded: "+pyjson.Str(lookup(section, "error"))), nil
	}
	class := t.plHostClass(nodes)
	out := obj("status", spyOK, "host_class", nilIfEmpty(class))
	name := plServiceName(nodes)
	if name == "" {
		t.plNoService(out, class)
		return out, nil
	}
	out.Set("service_ord", platformServicesOrd+"/"+name)
	out.Set("type", nodeType(nodes, name))
	view := t.newServiceView(subtree(nodes, name))
	values, notes := pyjson.NewObject(), pyjson.NewObject()
	for _, slot := range plSlots {
		v, note := plValue(view, slot)
		values.Set(slot, v)
		if note != "" {
			notes.Set(slot, note)
		}
	}
	out.Set("slots", values)
	out.Set("slot_notes", notes)
	warnings := plWarnings(values, strArgOK(args, "storage_cap"), out)
	out.Set("warnings", warnings)
	out.Set("loss_window_note", plLossWindowNote)
	out.Set("detail_view", plDetailView)
	t.recordRead("n4_power_loss_readiness", "", args, 1)
	return out, nil
}

// plNoService is the reply of a station whose PlatformServices holds no DataRecoveryService: not
// applicable on a Supervisor, a warning on a controller.
func (t *Tools) plNoService(out *pyjson.Object, class string) {
	out.Set("slots", nil)
	out.Set("loss_window_note", plLossWindowNote)
	switch class {
	case hostSupervisor:
		out.Set("status", "not_applicable")
		out.Set("reason", plNotApplicable)
		out.Set("warnings", []any{})
	default:
		out.Set("status", "no_service")
		warnings := []any{}
		if class == hostController {
			warnings = append(warnings, plWarning("no_service_on_controller", "no DataRecoveryService is under Services/PlatformServices on a "+
				"controller: nothing between a change and the next station save is recorded, so a hard power cut loses it. The service needs the "+
				"licence feature and a host with /dev/chunkfs (QNX) or a mount path (NPSDK)", plSource+":633-659"))
		} else {
			out.Set("reason", "the host class (controller or Supervisor) could not be told from the SystemService, so no warning is made")
		}
		out.Set("warnings", warnings)
	}
}

// plHostClass is hostController or hostSupervisor from the SystemService in the same load, "" when it does not tell.
func (t *Tools) plHostClass(nodes *pyjson.Object) string {
	if box.Node(nodes, "SystemService") == nil {
		return ""
	}
	_, class, _, _ := t.newServiceView(subtree(nodes, "SystemService")).faults()
	return class
}

// plServiceName is the name of the child whose type ends in DataRecoveryService, "" when there is none.
func plServiceName(nodes *pyjson.Object) string {
	for _, name := range box.Children(nodes, "").Keys() {
		if strings.HasSuffix(nodeType(nodes, name), drsTypeSuffix) {
			return name
		}
	}
	return ""
}

// subtree is the nodes at and below name, the component itself as "".
func subtree(nodes *pyjson.Object, name string) *pyjson.Object {
	out := pyjson.NewObject()
	for _, k := range nodes.Keys() {
		v, _ := nodes.Get(k)
		switch {
		case k == name:
			out.Set("", v)
		case strings.HasPrefix(k, name+"/"):
			out.Set(k[len(name)+1:], v)
		}
	}
	return out
}

// plValue is a slot's value (its display text when the load gives one, as an enum does) and the note
// that says why it is nil.
func plValue(v *serviceView, name string) (any, string) {
	if node := box.Node(v.nodes, name); node != nil {
		if d, ok := lookup(node, "d").(string); ok && strings.TrimSpace(d) != "" && lookup(node, "t") != "baja:Boolean" {
			return d, ""
		}
	}
	return v.value(name)
}

// strArgOK is an optional integer argument as a number, nil when it is not given.
func strArgOK(args *pyjson.Object, key string) any {
	if _, ok := args.Get(key); !ok {
		return nil
	}
	return intArg(args, key, 0)
}
