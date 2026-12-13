package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DeliverTaskResult sends a settled task's result to its enqueuer, not its runner.
func DeliverTaskResult(ctx context.Context, db *store.Store, install *types.InstallSettings, taskID string, logger types.Logger) error {
	task, err := db.TaskById(ctx, taskID)
	if err != nil || task == nil {
		return err
	}
	attempts, err := db.AttemptsOf(ctx, taskID)
	if err != nil {
		return err
	}
	var settled *types.AttemptRow
	for index := len(attempts) - 1; index >= 0; index-- {
		attempt := attempts[index]
		if attempt.Outcome != nil {
			settled = &attempt
			break
		}
	}
	if settled == nil || settled.AgentId == task.EnqueuedBy {
		return nil
	}
	runner, err := db.AgentById(ctx, settled.AgentId)
	if err != nil {
		return err
	}
	runnerName := settled.AgentId
	if runner != nil {
		runnerName = runner.Name
	}
	body, err := taskResultBody(runnerName, task.Text, *settled)
	if err != nil {
		return err
	}
	if install == nil {
		return nil
	}
	fleet := types.OrchSettingsFleet{CrossSpace: install.Fleet.CrossSpace}
	_ = QueueMessage(ctx, db, fleet, task.EnqueuedBy, protocol.MessageRow{From: settled.AgentId, Sender: runnerName, Text: body}, logger)
	return nil
}

func taskResultBody(runnerName, taskText string, settled types.AttemptRow) (string, error) {
	if settled.Outcome == nil {
		return "", nil
	}
	if *settled.Outcome == types.TaskAttemptOutcomeDone {
		result := "undefined"
		if len(settled.Result) != 0 {
			var compact bytes.Buffer
			if err := json.Compact(&compact, settled.Result); err != nil {
				return "", err
			}
			result = compact.String()
		}
		return fmt.Sprintf("[result from %s] %s\n%s", runnerName, taskText, result), nil
	}
	failure := "no error recorded"
	if settled.Error != nil {
		failure = *settled.Error
	}
	return fmt.Sprintf("[failed on %s] %s\n%s", runnerName, taskText, failure), nil
}
