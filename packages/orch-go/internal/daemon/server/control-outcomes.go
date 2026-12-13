package server

import (
	"context"
	"encoding/json"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// RecordControlOutcome records an agent's report of a control command and hands it to whoever waits on it.
func RecordControlOutcome(ctx context.Context, directory types.OrchDir, report types.ControlOutcomeReport, db *store.Store, now func() time.Time) error {
	settledAt := now().UnixMilli()
	if err := db.InsertControlOutcome(ctx, types.ControlOutcomeRecord{
		ID:        report.ID,
		AgentID:   report.Key,
		Command:   report.Command,
		Requested: report.Requested,
		SettledAt: float64(settledAt),
		Error:     report.Error,
	}); err != nil {
		return err
	}
	reportData, err := json.Marshal(report)
	if err != nil {
		return err
	}
	var outcome types.PresenceRecord
	if err := json.Unmarshal(reportData, &outcome); err != nil {
		return err
	}
	timestamp, err := json.Marshal(now().UnixMilli())
	if err != nil {
		return err
	}
	outcome["ts"] = timestamp
	presence.AppendOutcome(report.Key, directory, outcome)
	control.SettleControlOutcome(report)
	return nil
}
