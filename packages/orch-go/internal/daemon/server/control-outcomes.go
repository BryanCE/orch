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
func RecordControlOutcome(ctx context.Context, report types.ControlOutcomeReport, db *store.Store, book *presence.Book, prompts *control.Prompts, now func() time.Time) error {
	settledAt := now().UnixMilli()
	requested, err := json.Marshal(report.Requested)
	if err != nil {
		return err
	}
	if err := db.InsertControlOutcome(ctx, types.ControlOutcomeRecord{
		ID:        types.DeliveryId(report.Id),
		AgentID:   types.AgentId(report.Key),
		Command:   report.Command,
		Requested: requested,
		SettledAt: float64(settledAt),
		Error:     report.Error,
	}); err != nil {
		return err
	}
	outcome, err := controlOutcomeRecord(report, now().UnixMilli())
	if err != nil {
		return err
	}
	book.AppendOutcome(report.Key, outcome)
	prompts.SettleControlOutcome(report)
	return nil
}

// controlOutcomeRecord is the line a control outcome writes: the report's own fields, and when orchd recorded it.
func controlOutcomeRecord(report types.ControlOutcomeReport, recordedAt int64) (types.PresenceRecord, error) {
	line := NewPresenceLine()
	line.Field("id")(json.Marshal(report.Id))
	line.Field("command")(json.Marshal(report.Command))
	line.Field("requested")(json.Marshal(report.Requested))
	if report.Applied != nil {
		line.Field("applied")(json.Marshal(report.Applied))
	}
	if report.Error != "" {
		line.Field("error")(json.Marshal(report.Error))
	}
	line.Field("key")(json.Marshal(report.Key))
	line.Field("ts")(json.Marshal(recordedAt))
	return line.Record()
}
