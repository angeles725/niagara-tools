package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
)

// Impls are the write tools this version ports, by name. A tool whose Impl has no Inverse and plans
// several ops fills plan.Planned.Undoes, or a halfway stop cannot list what undoes the sent ops.
var Impls = map[string]plan.Impl{
	"n4_set_slot":               SetSlot,
	"n4_set_flags":              SetFlags,
	"n4_invoke_action":          InvokeAction,
	"n4_create_component":       CreateComponent,
	"n4_create_role":            CreateRole,
	"n4_create_user":            CreateUser,
	"n4_add_history":            AddHistory,
	"n4_add_alarm":              AddAlarm,
	"n4_ack_alarm":              AckAlarm,
	"n4_alarm_note":             AlarmNote,
	"n4_alarm_force_clear":      AlarmForceClear,
	"n4_alarm_ext_enable":       AlarmExtEnable,
	"n4_remove_history":         RemoveHistory,
	"n4_copy_component":         CopyComponent,
	"n4_apply":                  Apply,
	"n4_replicate_points":       ReplicatePoints,
	"n4_deploy_template":        DeployTemplate,
	"n4_create_link":            CreateLink,
	"n4_rename_component":       RenameComponent,
	"n4_reorder_slots":          ReorderSlots,
	"n4_discover_devices":       DiscoverDevices,
	"n4_discover_points":        DiscoverPoints,
	"n4_global_discover_run":    GlobalDiscoverRun,
	"n4_make_station_template":  MakeStationTemplate,
	"n4_register_bacnet_spyder": RegisterSpyder,
	"n4_spyder_program":         SpyderProgram,
	"n4_remove_component":       RemoveComponent,
	"n4_rollback":               Rollback,
	"n4_save_station":           SaveStation,
	"n4_set_schedule":           SetSchedule,
	"n4_set_tags":               SetTags,
}

// Register serves the write tools this version ports through e; every other write tool keeps
// answering jsonrpc.NotImplemented.
func Register(s *jsonrpc.Server, e *plan.Engine) {
	s.EnableWrites()
	for name, impl := range Impls {
		s.Handlers[name] = e.Handler(name, impl)
	}
}
