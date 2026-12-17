package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// deliverTaskResult sends a settled task's result to its enqueuer, not its runner.
func deliverTaskResult(ctx context.Context, thisHost hosts.Here, wake *wakeSignal, db *store.Store, install *types.GlobalSettings, taskID types.TaskId, at time.Time, logger types.Logger) error {
	task, err := db.TaskByID(ctx, taskID)
	if err != nil || task == nil {
		return err
	}
	attempts, err := db.AttemptsOf(ctx, taskID)
	if err != nil {
		return err
	}
	settled := latestSettledAttempt(attempts)
	if settled == nil || settled.AgentId == task.EnqueuedBy {
		return nil
	}
	runner, err := db.AgentByID(ctx, types.AgentId(settled.AgentId))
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
	_, err = queueMessage(ctx, thisHost, wake, db, fleet, task.EnqueuedBy, messageBody{From: settled.AgentId, Sender: runnerName, Text: body}, at, logger)
	// A walled enqueuer has nowhere to receive; the settlement stands.
	if errors.Is(err, authority.ErrWalled) {
		return nil
	}
	return err
}

// latestSettledAttempt returns the last attempt with an outcome, or nil when no attempt has one.
func latestSettledAttempt(attempts []store.TaskAttemptRow) *orchd.TaskAttempt {
	for index := len(attempts) - 1; index >= 0; index-- {
		attempt := attempts[index]
		if attempt.Outcome.Set {
			return &attempt.TaskAttempt
		}
	}
	return nil
}

func taskResultBody(runnerName, taskText string, settled orchd.TaskAttempt) (string, error) {
	if !settled.Outcome.Set {
		return "", nil
	}
	if settled.Outcome.Value == types.TaskAttemptOutcomeDone {
		result := "undefined"
		if settled.Result != nil {
			raw, err := settled.Result.MarshalJSON()
			if err != nil {
				return "", err
			}
			var compact bytes.Buffer
			if err := json.Compact(&compact, raw); err != nil {
				return "", err
			}
			result = compact.String()
		}
		return fmt.Sprintf("[result from %s] %s\n%s", runnerName, taskText, result), nil
	}
	failure := "no error recorded"
	if settled.Error.Set {
		failure = settled.Error.Value
	}
	return fmt.Sprintf("[failed on %s] %s\n%s", runnerName, taskText, failure), nil
}
