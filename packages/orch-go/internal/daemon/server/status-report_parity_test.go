package server_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func normalizeStatusReportValue(t *testing.T, value any) any {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var plain any
	if err := json.Unmarshal(encoded, &plain); err != nil {
		t.Fatal(err)
	}
	return normalizeStatusReportDispatch(plain)
}

func normalizeStatusReportDispatch(value any) any {
	switch item := value.(type) {
	case []any:
		for i, child := range item {
			item[i] = normalizeStatusReportDispatch(child)
		}
		return item
	case map[string]any:
		for key, child := range item {
			if key == "dispatchId" && child != nil {
				item[key] = "<id>"
			} else {
				item[key] = normalizeStatusReportDispatch(child)
			}
		}
		return item
	default:
		return value
	}
}

func TestStatusReportParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/status-report.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	db := state.Store.Get()
	publish := func(orchd.NotifyEvent) {}
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			got, err := runStatusReportCall(ctx, t, call, state, db, publish)
			if err != nil {
				parity.SameError(t, call, err)
				return
			}
			parity.Same(t, call, normalizeStatusReportValue(t, got))
		})
	}
}

func runStatusReportCall(ctx context.Context, t *testing.T, call parity.Call, state *server.DaemonState, db *store.Store, publish func(orchd.NotifyEvent)) (any, error) {
	key := parity.Arg[string](t, call, 0)
	var got any
	var err error
	switch call.Fn {
	case "writeAgentState":
		patch := parity.Arg[types.PlaceFreeStatusPatch](t, call, 1)
		now := parity.Arg[int64](t, call, 2)
		var written any
		written, err = server.WriteAgentState(state, ctx, db, types.AgentId(key), patch, now)
		if err == nil {
			got = map[string]any{"written": written, "read": statusReportEffects(t, ctx, db, key)["status"]}
		}
	case "openLaunchRun":
		prompt := parity.Arg[string](t, call, 1)
		now := parity.Arg[int64](t, call, 2)
		err = server.OpenLaunchRun(state, ctx, db, key, prompt, now)
		if err == nil {
			got = statusReportEffects(t, ctx, db, key)
		}
	case "acceptPromptReport":
		prompt := parity.Arg[string](t, call, 1)
		now := parity.Arg[int64](t, call, 2)
		var accepted server.ReportAccepted
		accepted, err = server.AcceptPromptReport(state, ctx, state.Directory, db, state.Control, key, prompt, nil, publish, now)
		if err == nil {
			got = statusReportWithAccepted(accepted, statusReportEffects(t, ctx, db, key))
		}
	case "acceptStatusReport":
		patch := parity.Arg[orchd.StatusPatch](t, call, 1)
		now := parity.Arg[int64](t, call, 2)
		var accepted server.ReportAccepted
		accepted, err = server.AcceptStatusReport(state, ctx, state.Directory, db, state.Control, key, patch, publish, now)
		if err == nil {
			got = statusReportWithAccepted(accepted, statusReportEffects(t, ctx, db, key))
		}
	case "acceptResultReport":
		result := parity.Arg[types.ResultReport](t, call, 1)
		now := parity.Arg[int64](t, call, 2)
		var accepted server.ReportAccepted
		accepted, err = server.AcceptResultReport(state, ctx, state.Directory, db, key, result, now)
		if err == nil {
			got = statusReportWithAccepted(accepted, statusReportEffects(t, ctx, db, key))
		}
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
	return got, err
}

func statusReportEffects(t *testing.T, ctx context.Context, db *store.Store, key string) map[string]any {
	t.Helper()
	row, err := db.SelectAgentStatus(ctx, types.AgentId(key))
	if err != nil {
		t.Fatal(err)
	}
	var status any = row
	var run any
	if row != nil && row.DispatchId.Set {
		run, err = db.SelectRun(ctx, types.DispatchId(row.DispatchId.Value))
		if err != nil {
			t.Fatal(err)
		}
	}
	return map[string]any{"status": status, "run": run}
}

func statusReportWithAccepted(accepted server.ReportAccepted, effects map[string]any) map[string]any {
	return map[string]any{"accepted": accepted, "status": effects["status"], "run": effects["run"]}
}
