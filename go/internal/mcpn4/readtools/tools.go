package readtools

import (
	"time"

	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// What the read tools share: the station client they need, the state they keep and the table
// that serves each tool by name.

// RootOrd is ROOT_ORD.
const RootOrd = "station:|slot:/"

// Client is what the tools need of a station client (*box.Client has it all).
type Client interface {
	Open() (any, error)
	LoadTree(ord string, depth int, opt box.LoadOptions) (*pyjson.Object, error)
	GetOrd(ord string, timeout float64, maxBytes int) (string, bool, error)
	GetFile(urlPath string, timeout float64, maxBytes int) (*box.File, error)
	BaseURL() string
	Close()
}

// aboutReader is a client that can read the oBIX About document; one that cannot is tier C.
type aboutReader interface {
	About(timeout float64, maxBytes int) (string, error)
}

// Factory is Context.client_factory: a client for cfg that calls onAuthError with each AuthError
// it raises. A client may ignore the hook: the dispatcher latches on the returned error too.
type Factory func(cfg box.Config, onAuthError func(*box.Error)) (Client, error)

// BoxFactory makes the real BOX client.
func BoxFactory(cfg box.Config, onAuthError func(*box.Error)) (Client, error) {
	c, err := box.New(cfg)
	if err != nil {
		return nil, err
	}
	c.OnAuthError = onAuthError
	return c, nil
}

// Tools is the state the read tools share.
type Tools struct {
	Ctx           *session.Context
	NewClient     Factory
	ServerVersion string
	// NiagaraHomes maps a station NAME to the Niagara installation directory the operator gave
	// for it (--niagara-home): where n4_license_info reads the licence files, when reachable.
	NiagaraHomes map[string]string
	// Audit is the write machinery's audit log (ctx.write.audit), nil in read-only mode.
	Audit interface {
		Append(entry *pyjson.Object) error
	}
	// Sleep and Now are n4_poll's wait and wall clock, time.Sleep and time.Now when nil (tests
	// advance a fake clock instead of waiting).
	Sleep func(seconds float64)
	Now   func() time.Time
	// undescribed is the types the station left out of a registry reply this session.
	undescribed undescribed
}

// Register serves the ported read tools on s, with t.Ctx as its session state.
func Register(s *jsonrpc.Server, t *Tools) {
	s.Ctx = t.Ctx
	s.Handlers["n4_connect"] = t.Connect
	s.Handlers["n4_help"] = s.Help
	s.Handlers["n4_describe_session"] = t.DescribeSession
	s.Handlers["n4_navigate"] = t.Navigate
	s.Handlers["n4_read_slots"] = t.ReadSlots
	s.Handlers["n4_list_links"] = t.ListLinks
	s.Handlers["n4_find_dangling_outputs"] = t.FindDanglingOutputs
	s.Handlers["n4_bql_query"] = t.BqlQuery
	s.Handlers["n4_read_history"] = t.ReadHistory
	s.Handlers["n4_export_history"] = t.ExportHistory
	s.Handlers["n4_read_audit"] = t.ReadAudit
	s.Handlers["n4_users_audit"] = t.UsersAudit
	s.Handlers["n4_security_policy"] = t.SecurityPolicy
	s.Handlers["n4_histories_audit"] = t.HistoriesAudit
	s.Handlers["n4_audit_trail_health"] = t.AuditTrailHealth
	s.Handlers["n4_log_summary"] = t.LogSummary
	s.Handlers["n4_read_alarms"] = t.ReadAlarms
	s.Handlers["n4_list_alarm_classes"] = t.ListAlarmClasses
	s.Handlers["n4_event_report"] = t.EventReport
	s.Handlers["n4_alarm_health"] = t.AlarmHealth
	s.Handlers["n4_refrigeration_faults"] = t.RefrigerationFaults
	s.Handlers["n4_alarm_text_check"] = t.AlarmTextCheck
	s.Handlers["n4_inventory"] = t.Inventory
	s.Handlers["n4_read_file"] = t.ReadFile
	s.Handlers["n4_list_px_views"] = t.ListPxViews
	s.Handlers["n4_px_summary"] = t.PxSummary
	s.Handlers["n4_px_binding_audit"] = t.PxBindingAudit
	s.Handlers["n4_list_batches"] = t.ListBatches
	s.Handlers["n4_session_retro_draft"] = t.SessionRetroDraft
	s.Handlers["n4_spy_page"] = t.SpyPage
	s.Handlers["n4_station_health"] = t.StationHealth
	s.Handlers["n4_license_info"] = t.LicenseInfo
	s.Handlers["n4_station_runtime"] = t.StationRuntime
	s.Handlers["n4_commissioning_report"] = t.CommissioningReport
	s.Handlers["n4_behavior_snapshot"] = t.BehaviorSnapshot
	s.Handlers["n4_behavior_diff"] = t.BehaviorDiff
	s.Handlers["n4_inventory_snapshot"] = t.InventorySnapshot
	s.Handlers["n4_inventory_diff"] = t.InventoryDiff
	registerSchedules(s, t)
	s.Handlers["n4_read_tags"] = t.ReadTags
	s.Handlers["n4_neql_query"] = t.NeqlQuery
	s.Handlers["n4_semantic_export"] = t.SemanticExport
	s.Handlers["n4_list_tag_dictionaries"] = t.ListTagDictionaries
	s.Handlers["n4_tag_coverage"] = t.TagCoverage
	s.Handlers["n4_list_templates"] = t.ListTemplates
	s.Handlers["n4_poll"] = t.Poll
	s.Handlers["n4_subscribe_point"] = t.SubscribePoint
	s.Handlers["n4_no_audit_slots"] = t.NoAuditSlots
	s.Handlers["n4_export_audit"] = t.ExportAudit
	s.Handlers["n4_job_leftovers"] = t.JobLeftovers
	s.Handlers["n4_heap_sample"] = t.HeapSample
	s.Handlers["n4_neql_cost_probe"] = t.NeqlCostProbe
	s.Handlers["n4_relation_explain"] = t.RelationExplain
	s.Handlers["n4_tag_service_audit"] = t.TagServiceAudit
	s.Handlers["n4_restart_forensics"] = t.RestartForensics
	s.Handlers["n4_dr_load_report"] = t.DrLoadReport
	s.Handlers["n4_power_loss_readiness"] = t.PowerLossReadiness
	s.Handlers["n4_restore_facts"] = t.RestoreFacts
	s.Handlers["n4_backup_preview"] = t.BackupPreview
	s.Handlers["n4_unaudited_sources"] = t.UnauditedSources
	s.Handlers["n4_explain_change"] = t.ExplainChange
	s.Handlers["n4_restart_state_audit"] = t.RestartStateAudit
	s.Handlers["n4_totalizer_audit"] = t.TotalizerAudit
	s.Handlers["n4_history_import_audit"] = t.HistoryImportAudit
	s.Handlers["n4_restart_readiness"] = t.RestartReadiness
	s.Handlers["n4_health_snapshot"] = t.HealthSnapshot
	s.Handlers["n4_health_diff"] = t.HealthDiff
	s.Handlers["n4_hvac_faults"] = t.HvacFaults
	s.Handlers["n4_point_tuning_state"] = t.PointTuningState
	s.Handlers["n4_poll_diagnostics"] = t.PollDiagnostics
	s.Handlers["n4_global_discover"] = t.GlobalDiscover
	s.Handlers["n4_mstp_report"] = t.MstpReport
	s.Handlers["n4_clock_check"] = t.ClockCheck
}

func toolError(format string, a ...any) error {
	return &jsonrpc.ToolError{Msg: fmt.Sprintf(format, a...)}
}
