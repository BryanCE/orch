package agent

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// thinkingLevel is one effort the model ladder can carry.
type thinkingLevel = types.ThinkingLevel

// resolvedModel is a model returned by the harness registry.
type resolvedModel struct {
	Provider string        `json:"provider"`
	ID       types.ModelId `json:"id"`
}

// findRegistryModel finds a registry model by provider and id.
type findRegistryModel func(provider, id string) *resolvedModel

// resolveRegistryModel resolves a model token, retrying registry misses according to policy.
func resolveRegistryModel(ctx context.Context, requested string, find findRegistryModel, retry types.RetryPolicy) (resolvedModel, *thinkingLevel, error) {
	value := requested
	split := policy.SplitThinkingSuffix(value)
	slash := strings.IndexByte(split.Bare, '/')
	if slash <= 0 || slash == len(split.Bare)-1 {
		return resolvedModel{}, nil, fmt.Errorf("Model must be a provider/id string")
	}
	provider, id := split.Bare[:slash], split.Bare[slash+1:]
	label := fmt.Sprintf("Model not in registry (session still booting?): %s", split.Bare)
	attempts := retry.Attempts
	if attempts == 0 {
		attempts = 8
		retry.DelayMs = 250
		retry.Backoff = 1
	}
	for attempt := int64(0); attempt < attempts; attempt++ {
		if model := find(provider, id); model != nil {
			if !split.Thinking.Set {
				return *model, nil, nil
			}
			level := types.ThinkingLevel(split.Thinking.Value)
			return *model, &level, nil
		}
		if attempt+1 < attempts {
			wait := float64(retry.DelayMs)
			for range attempt {
				wait *= retry.Backoff
			}
			if retry.DelayMs > 0 {
				if err := shared.SleepWithin(ctx, int64(wait)); err != nil {
					return resolvedModel{}, nil, err
				}
			}
		}
	}
	return resolvedModel{}, nil, errors.New(label)
}

func resolveRegistryModelJSON(ctx context.Context, requested json.RawMessage, find findRegistryModel, retry types.RetryPolicy) (resolvedModel, *thinkingLevel, error) {
	var value string
	if err := json.Unmarshal(requested, &value); err != nil {
		return resolvedModel{}, nil, errors.New("Model must be a provider/id string")
	}
	return resolveRegistryModel(ctx, value, find, retry)
}

// modelControl exposes the model control commands and harness-selection callbacks.
type modelControl struct {
	ApplyControlCommand   func(model, id string) error
	onSessionStart        func() error
	onModelSelect         func(resolvedModel) error
	onThinkingLevelSelect func(thinkingLevel) error
	reassert              func() error
}

// createModelControl creates the extension host's model-delivery applier.
func createModelControl(ctx context.Context, find findRegistryModel, setModel func(resolvedModel) error, getThinkingLevel func() *thinkingLevel, setThinkingLevel func(thinkingLevel), reportOutcome func(orchd.ControlOutcomeBody) error, refreshPresence func()) modelControl {
	var pin *resolvedModel
	var pinThinking *thinkingLevel
	applying := false
	apply := func(model resolvedModel, thinking *thinkingLevel) error {
		applying = true
		defer func() { applying = false }()
		return applyResolvedModel(model, thinking, setModel, setThinkingLevel)
	}
	applyCommand := func(model, id string) error {
		resolved, thinking, err := resolveRegistryModel(ctx, model, find, types.RetryPolicy{Retryable: retry.EachError})
		outcome := buildModelOutcome(id, fmt.Sprint(model))
		if err != nil {
			outcome.Error = err.Error()
		} else if err = apply(resolved, thinking); err != nil {
			outcome.Error = err.Error()
		} else {
			pin = &resolved
			pinThinking = thinking
			markModelApplied(&outcome, resolved, getThinkingLevel)
		}
		if reportErr := reportOutcome(outcome); reportErr != nil {
			return reportErr
		}
		refreshPresence()
		return nil
	}
	reassert := func() error {
		if pin == nil || applying {
			return nil
		}
		id, err := generateOutcomeID()
		if err != nil {
			return err
		}
		outcome := buildModelOutcome(id, policy.ModelSpec(pin.Provider+"/"+string(pin.ID), thinkingText(pinThinking)))
		if err := apply(*pin, pinThinking); err != nil {
			outcome.Error = err.Error()
		} else {
			markModelApplied(&outcome, *pin, getThinkingLevel)
		}
		refreshPresence()
		return reportOutcome(outcome)
	}
	return modelControl{ApplyControlCommand: applyCommand, onSessionStart: reassert, onModelSelect: func(model resolvedModel) error {
		if !decideModelReassert(model, pin, applying) {
			return nil
		}
		return reassert()
	}, onThinkingLevelSelect: func(level thinkingLevel) error {
		if !decideThinkingReassert(level, pin, pinThinking, applying) {
			return nil
		}
		return reassert()
	}, reassert: reassert}
}

// applyResolvedModel sets the model, then the thinking level when one is given.
func applyResolvedModel(model resolvedModel, thinking *thinkingLevel, setModel func(resolvedModel) error, setThinkingLevel func(thinkingLevel)) error {
	if err := setModel(model); err != nil {
		return err
	}
	if thinking != nil {
		setThinkingLevel(*thinking)
	}
	return nil
}

// buildModelOutcome starts a model control outcome for the command id and the requested model.
func buildModelOutcome(id, requested string) orchd.ControlOutcomeBody {
	outcome := orchd.ControlOutcomeBody{Id: id, Command: "model"}
	outcome.Requested.Model = requested
	return outcome
}

// markModelApplied records the model and the current thinking level as applied on the outcome.
func markModelApplied(outcome *orchd.ControlOutcomeBody, model resolvedModel, getThinkingLevel func() *thinkingLevel) {
	outcome.Applied = &struct {
		Model    string              `json:"model"`
		Thinking orchd.ThinkingLevel `json:"thinking,omitempty"`
	}{Model: model.Provider + "/" + string(model.ID)}
	if thinking := getThinkingLevel(); thinking != nil {
		outcome.Applied.Thinking = types.ThinkingLevel(*thinking)
	}
}

// generateOutcomeID returns a random 16-byte hex id for a control outcome.
func generateOutcomeID() (string, error) {
	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(idBytes), nil
}

// decideModelReassert reports whether a selected model differs from the pinned one and the pin must be reasserted.
func decideModelReassert(model resolvedModel, pin *resolvedModel, applying bool) bool {
	return !applying && pin != nil && (model.Provider != pin.Provider || model.ID != pin.ID)
}

// decideThinkingReassert reports whether a selected thinking level differs from the pinned one and the pin must be reasserted.
func decideThinkingReassert(level thinkingLevel, pin *resolvedModel, pinThinking *thinkingLevel, applying bool) bool {
	return !applying && pin != nil && pinThinking != nil && level != *pinThinking
}
func thinkingText(value *thinkingLevel) orchd.Optional[string] {
	if value == nil {
		return orchd.Optional[string]{}
	}
	return orchd.Some(string(*value))
}
