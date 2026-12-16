package agent

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// thinkingLevel is one effort the model ladder can carry.
type thinkingLevel = types.ThinkingLevel

// resolvedModel is a model returned by the harness registry.
type resolvedModel struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
}

// findRegistryModel finds a registry model by provider and id.
type findRegistryModel func(provider, id string) *resolvedModel

// resolveRegistryModel resolves a model token, retrying registry misses according to policy.
func resolveRegistryModel(requested string, find findRegistryModel, retry types.RetryPolicy) (resolvedModel, *thinkingLevel, error) {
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
				time.Sleep(time.Duration(wait) * time.Millisecond)
			}
		}
	}
	return resolvedModel{}, nil, errors.New(label)
}

func resolveRegistryModelJSON(requested json.RawMessage, find findRegistryModel, retry types.RetryPolicy) (resolvedModel, *thinkingLevel, error) {
	var value string
	if err := json.Unmarshal(requested, &value); err != nil {
		return resolvedModel{}, nil, errors.New("Model must be a provider/id string")
	}
	return resolveRegistryModel(value, find, retry)
}

// ModelControl exposes the model control commands and harness-selection callbacks.
type ModelControl struct {
	ApplyControlCommand   func(model, id string) error
	OnSessionStart        func() error
	OnModelSelect         func(resolvedModel) error
	OnThinkingLevelSelect func(thinkingLevel) error
	Reassert              func() error
}

// createModelControl creates the extension host's model-delivery applier.
func createModelControl(find findRegistryModel, setModel func(resolvedModel) error, getThinkingLevel func() *thinkingLevel, setThinkingLevel func(thinkingLevel), reportOutcome func(types.ControlOutcome) error, refreshPresence func()) ModelControl {
	var pin *resolvedModel
	var pinThinking *thinkingLevel
	applying := false
	apply := func(model resolvedModel, thinking *thinkingLevel) error {
		applying = true
		defer func() { applying = false }()
		if err := setModel(model); err != nil {
			return err
		}
		if thinking != nil {
			setThinkingLevel(*thinking)
		}
		return nil
	}
	applied := func(model resolvedModel) *types.ControlApplied {
		result := &types.ControlApplied{Model: model.Provider + "/" + model.ID}
		if thinking := getThinkingLevel(); thinking != nil {
			level := types.ThinkingLevel(*thinking)
			result.Thinking = orchd.Some(level)
		}
		return result
	}
	applyCommand := func(model, id string) error {
		resolved, thinking, err := resolveRegistryModel(model, find, types.RetryPolicy{Retryable: retry.EachError})
		outcome := types.ControlOutcome{ID: id, Command: "model", Requested: types.ControlRequested{Model: fmt.Sprint(model)}}
		if err != nil {
			outcome.Error = err.Error()
		} else if err = apply(resolved, thinking); err != nil {
			outcome.Error = err.Error()
		} else {
			pin = &resolved
			pinThinking = thinking
			outcome.Applied = applied(resolved)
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
		idBytes := make([]byte, 16)
		if _, err := rand.Read(idBytes); err != nil {
			return err
		}
		id := hex.EncodeToString(idBytes)
		outcome := types.ControlOutcome{ID: id, Command: "model", Requested: types.ControlRequested{Model: policy.ModelSpec(pin.Provider+"/"+pin.ID, thinkingText(pinThinking))}}
		if err := apply(*pin, pinThinking); err != nil {
			outcome.Error = err.Error()
		} else {
			outcome.Applied = applied(*pin)
		}
		refreshPresence()
		return reportOutcome(outcome)
	}
	return ModelControl{ApplyControlCommand: applyCommand, OnSessionStart: reassert, OnModelSelect: func(model resolvedModel) error {
		if applying || pin == nil || (model.Provider == pin.Provider && model.ID == pin.ID) {
			return nil
		}
		return reassert()
	}, OnThinkingLevelSelect: func(level thinkingLevel) error {
		if applying || pin == nil || pinThinking == nil || level == *pinThinking {
			return nil
		}
		return reassert()
	}, Reassert: reassert}
}
func thinkingText(value *thinkingLevel) orchd.Optional[string] {
	if value == nil {
		return orchd.Optional[string]{}
	}
	return orchd.Some(string(*value))
}
